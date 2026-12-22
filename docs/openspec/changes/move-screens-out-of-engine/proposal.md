# Proposal

## Why

Parking lot (no milestone). `engine/screens` is mostly transport code: `ScreenConn` holds a WebSocket connection, `play.go` decodes proto messages and `state/proto.go` converts to them. It is the only part of `engine` that imports `infrastructure` (logging), which the layer rules forbid.

## What Changes

- Move `engine/screens` and `engine/screens/state` to `infrastructure/transport/screens`
- Keep the rules without transport in `engine`: who may access a screen, and what fog hides
- `application.DeviceService` uses a port for the connected screens instead of `*screens.ScreenManager`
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
