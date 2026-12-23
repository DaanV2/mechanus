// Package websocket accepts the WebSocket connections of screens and of the pages people work on, and authenticates them.
// Screens are handed to the screen manager, pages are told which of the topics they follow changed.
//
// See docs/architecture/communication for the protocols: websocket.md for screens, updates.md for pages.
package websocket
