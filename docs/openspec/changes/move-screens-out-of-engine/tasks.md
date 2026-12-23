# Tasks

## 1. Split off the rules

- [ ] 1.1 Separate the access and fog rules from the connection and proto code, with unit tests next to them in `engine`
- [ ] 1.2 Add a port in `application/services/devices` for listing and closing the connections of a device, used by its `Service`

## 2. Move the transport code

- [ ] 2.1 Move the rest to `infrastructure/transport/screens`; `go list` shows no import of `infrastructure` or `proto` in `engine`
- [ ] 2.2 Update the tracer and meter scope names, and the docs in docs/architecture and docs/configuration/opentelemetry.md
- [ ] 2.3 Run `just server checks` and the browser tests

## 3. Split incoming from outgoing

- [ ] 3.1 Handle client messages (move, camera, fog, ping, ruler) in a type that gets the controller in its constructor, and remove `SetController` from `ScreenManager`; verify the WebSocket and controller specs
- [ ] 3.2 Move `Controller` from `infrastructure/outputs/screen` to the incoming side; verify that `outputs/screen` no longer calls `SceneService`
- [ ] 3.3 Move the touch rules of `Controller` (touch mode, touch lock, whom a touch screen acts as) into the scene use cases, checked under the lock of the change itself, with the room that is read for it; verify with unit tests, that `Controller` only decodes, calls and translates errors, and that a play action from a touch device reads the room once
- [ ] 3.4 Keep the span per message and the logs of refused and failed actions; verify with the tracing specs
- [ ] 3.5 Draw the path of a play action in docs/architecture/server.md
- [ ] 3.6 Run `just server checks` and the browser tests

## Workflow follow-up

- Record anything deferred in an open change, then archive this one and update the milestone list in docs/openspec/README.md.
