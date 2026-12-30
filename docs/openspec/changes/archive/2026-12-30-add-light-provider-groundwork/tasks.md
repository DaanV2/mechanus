# Tasks

## 1. Lights and the shared driver

- [x] 1.1 Add `engine/lights` (light, capabilities, action, fitting an instruction); verify with unit tests covering each capability, colour to temperature, off, brightness 0 and an empty colour
- [x] 1.2 Add the `Provider` port and the driver in `application/services/lights`; verify with tests against a fake provider, through `devices.Monitor` and `SceneService`
- [x] 1.3 Logs: what is left out for a light at `Debug`; verify no failure is logged twice
- [x] 1.4 Update docs/architecture/scenes.md (Lights, Status) and scene-service.md (driver framework, adding a light provider)

## 2. Virtual lights

- [x] 2.1 Add the virtual provider and `integrations.virtual.lights`, wire it in `components/outputs.go` and `cmd/server.go`; verify with tests and that the settings docs are generated
- [x] 2.2 Logs: enabled and every action at `Info`
- [x] 2.3 Document it in docs/configuration/integrations.md

## 3. Checks

- [x] 3.1 Run `just server lint`, `test`, `vet`, `vulncheck`, `documentation-check` and `just spec validate`, fix every reported issue

## Workflow follow-up

- Deferred work is recorded in `add-light-picker`.
- Archive the change and update its entry in the milestone list in docs/openspec/README.md.
