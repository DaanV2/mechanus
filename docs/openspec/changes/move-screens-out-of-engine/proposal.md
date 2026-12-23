# Proposal

## Why

Parking lot (no milestone). `engine/screens` is mostly transport code: `ScreenConn` holds a WebSocket connection, `play.go` decodes proto messages and `state/proto.go` converts to them. It is the only part of `engine` that imports `infrastructure` (logging), which the layer rules forbid.

It also makes the flow of a play action hard to follow. A token moved on a screen goes from the WebSocket to `engine/screens`, through a controller set afterwards with `SetController`, to `outputs/screen.Controller`, to `SceneService`, and back through the dispatcher and `outputs/screen.Driver` to `engine/screens`. Who may move a token is decided in a package for outputs.

## What Changes

- Move `engine/screens` and `engine/screens/state` to `infrastructure/transport/screens`
- Keep the rules without transport in `engine`: who may access a screen, and what fog hides
- `application.DeviceService` uses a port for the connected screens instead of `*screens.ScreenManager`
- What comes in from a screen and what goes out to it are apart: the screens only send, and incoming messages are handled on the transport side, by a handler that gets the controller in its constructor. `ScreenManager.SetController` goes away
- `outputs/screen` only holds the driver, its `Controller` moves to the incoming side
- Who may move or point at something right now (touch mode, touch lock, whom a touch screen acts as) is decided in the use case, next to `CheckControl`, instead of in `Controller`. A plain role check stays with whoever receives the message. A play action from a touch device then reads the room once, instead of twice
- No behaviour change

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

- server/engine/screens, server/application/device_service.go, server/components/build.go
- server/infrastructure/outputs/screen, server/infrastructure/transport/websocket, server/infrastructure/transport/grpc
- The OpenTelemetry scope names of the package, which hold its path, and the docs that name it
