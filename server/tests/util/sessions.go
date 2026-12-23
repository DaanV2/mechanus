package util_test

import (
	appevents "github.com/DaanV2/mechanus/server/application/events"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
)

// Sessions returns a session handler that nobody listens to.
func Sessions(store appscenes.SessionStore) *appscenes.SessionHandler {
	return appscenes.NewSessionHandler(store, &appevents.SessionEvents{})
}
