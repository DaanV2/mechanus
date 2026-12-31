# Tasks

## 1. Home Assistant

- [ ] 1.1 Add the `integrations.homeassistant` config set and register it in `cmd/server.go`; verify config docs are generated
- [ ] 1.2 Implement a Home Assistant `lights.Provider` (list lights with their capabilities, carry out actions, answer listings from memory, a span per call to it) and register it through the shared light driver; verify with tests against a fake Home Assistant
- [ ] 1.3 Document setup in docs/configuration/integrations/home-assistant.md
- [ ] 1.4 Run `just server lint` and `just server test` and fix every reported issue

## Workflow follow-up

- Archive the change and update its entry in the milestone list in docs/openspec/README.md.
