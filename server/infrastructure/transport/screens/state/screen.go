package state

import (
	"time"

	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
)

// ScreenState represents the complete state of a screen.
type ScreenState struct {
	Environment  *Environment      `json:"environment"`             // Environment state
	Grid         *GridSettings     `json:"grid"`                    // Grid settings
	Layers       []*Layer          `json:"layers"`                  // List of layers, each containing entities, bottom first
	View         *View             `json:"view"`                    // What the screen shows
	Camera       *Camera           `json:"camera"`                  // Which part of the view is visible
	Fog          *Fog              `json:"fog,omitempty"`           // Fog of war, nil for a view without one
	Touch        devices.TouchMode `json:"touch,omitempty"`         // What the device's touch screen may do
	Ruler        *scenes.Ruler     `json:"ruler,omitempty"`         // How distances on a battle map are counted
	MapID        string            `json:"mapId,omitempty"`         // Which battle map is shown
	SplashScreen *SplashScreen     `json:"splash_screen,omitempty"` // Optional splash screen, if nil assumed to be not shown
}

// NewScreenState creates a new screen state with default values.
func NewScreenState() *ScreenState {
	return &ScreenState{
		Environment: &Environment{
			// Noon. The date does not matter, but has to be one a proto timestamp can hold
			CurrentTime:     time.Date(1970, time.January, 1, 12, 0, 0, 0, time.UTC),
			BackgroundColor: "#000000",
			LightIntensity:  1,
		},
		Grid: &GridSettings{
			XOffset:   0,
			YOffset:   0,
			XRatio:    1,
			YRatio:    1,
			Show:      false,
			CellSize:  1,
			LineColor: "#000000",
		},
		Layers: []*Layer{},
		View: &View{
			Kind: scenes.ViewBlank,
		},
		Camera: &Camera{
			Zoom: 1,
		},
		SplashScreen: nil,
	}
}
