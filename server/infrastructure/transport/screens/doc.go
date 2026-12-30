// Package screens is the WebSocket side of the screens.
//
// Going out: the [ScreenManager] keeps a handler per screen device, which holds the screen's state and sends it, and
// every change of it, to the connections of the screen.
//
// Coming in: the [MessageHandler] handles what a connection sends and hands the play actions to the [SceneController],
// which [Controller] implements on the scene use cases.
package screens
