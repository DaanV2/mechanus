package components

import (
	"github.com/DaanV2/mechanus/server/application"
	"github.com/DaanV2/mechanus/server/application/services/scenes"
	enginescenes "github.com/DaanV2/mechanus/server/engine/scenes"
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
	rooms scenes.RoomConfigStore,
	screens *screen.Driver,
) (*scenes.Dispatcher, *application.DeviceMonitor, []events.Hookfn[*enginescenes.Transition], error) {
	monitor := application.NewDeviceMonitor(rooms, outputs.GetConfig().ApplyTimeout)
	drivers := []scenes.OutputDriver{monitor.Track(screens)}
	var onSceneChange []events.Hookfn[*enginescenes.Transition]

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
	return scenes.NewDispatcher(rooms, []scenes.BattleMapDriver{screens}, drivers...), monitor, onSceneChange, nil
}
