package components

import (
	appdevices "github.com/DaanV2/mechanus/server/application/services/devices"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/events"
	"github.com/DaanV2/mechanus/server/infrastructure/lifecycle"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/mqtt"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/screen"
)

// createDispatcher wires the output drivers of the configured integrations into a dispatcher. New integrations are
// added here. Returned with it are the functions of drivers that want to know about scene changes.
func createDispatcher(
	lfManager *lifecycle.Manager,
	rooms appscenes.RoomConfigStore,
	screens *screen.Driver,
) (*appscenes.Dispatcher, *appdevices.Monitor, []events.Hookfn[*scenes.Transition], error) {
	monitor := appdevices.NewMonitor(rooms, outputs.GetConfig().ApplyTimeout)
	drivers := []appscenes.OutputDriver{monitor.Track(screens)}
	var onSceneChange []events.Hookfn[*scenes.Transition]

	if cfg := mqtt.GetConfig(); cfg.Enabled() {
		driver, err := mqtt.NewDriver(&cfg)
		if err != nil {
			return nil, nil, nil, err
		}
		lfManager.Add(driver)
		drivers = append(drivers, monitor.Track(driver))
		onSceneChange = append(onSceneChange, driver.SceneChanged)
	}

	// Token and camera moves reach the screens without re-sending the whole battle map
	return appscenes.NewDispatcher(rooms, []appscenes.BattleMapDriver{screens}, drivers...), monitor, onSceneChange, nil
}
