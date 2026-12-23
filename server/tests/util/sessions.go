package util_test

import (
	appevents "github.com/DaanV2/mechanus/server/application/events"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
)

// Sessions returns a session handler for the scene service, that nobody listens to.
func Sessions(service *appscenes.SceneService) *appscenes.SessionHandler {
	return appscenes.NewSessionHandler(service, &appevents.SessionEvents{})
}
