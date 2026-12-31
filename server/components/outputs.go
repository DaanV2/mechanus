package components

import (
	appevents "github.com/DaanV2/mechanus/server/application/events"
	appdevices "github.com/DaanV2/mechanus/server/application/services/devices"
	applights "github.com/DaanV2/mechanus/server/application/services/lights"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/lifecycle"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/connections"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/screen"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/virtual"
)

// createDispatcher wires the output drivers of the configured integrations into a dispatcher. New integrations are
// added here. Drivers that want to know about scene changes listen to the events.
func createDispatcher(
	lfManager *lifecycle.Manager,
	events *appevents.SceneEvents,
	rooms appscenes.RoomConfigStore,
	screens *screen.Driver,
	links *connections.Manager,
) (*appscenes.Dispatcher, *appdevices.Monitor, error) {
	monitor := appdevices.NewMonitor(rooms, outputs.GetConfig().ApplyTimeout)
	drivers := []appscenes.OutputDriver{monitor.Track(screens)}

	// Hue and MQTT are always registered, what they connect to can change while running
	for _, driver := range links.Drivers() {
		drivers = append(drivers, monitor.Track(driver))
	}
	events.AfterSceneChange.Register(links.SceneChanged)

	if virtual.GetConfig().Lights {
		lights := virtual.NewLights()
		lfManager.Add(lights)
		drivers = append(drivers, monitor.Track(applights.NewDriver(lights)))
	}

	// Token and camera moves reach the screens without re-sending the whole battle map
	return appscenes.NewDispatcher(rooms, []appscenes.BattleMapDriver{screens}, drivers...), monitor, nil
}
