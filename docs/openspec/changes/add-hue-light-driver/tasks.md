# Tasks

## 1. Philips Hue

- [x] 1.1 Add the `integrations.hue` config set and register it in `cmd/server.go`; verify config docs are generated
- [x] 1.2 Implement a Philips Hue `lights.Provider` (list lights, rooms, zones and entertainment areas with their capabilities, carry out actions, answer listings from memory, a span per call to it) and register it through the shared light driver; verify with tests against a fake Philips Hue
- [x] 1.3 Document setup in docs/configuration/integrations.md
- [x] 1.4 Run `just server lint` and `just server test` and fix every reported issue

## 2. Real hardware

- [ ] 2.1 Try it against a real bridge: connecting (certificate), listing and reachability, each kind of target, fade, effects, stopping an effect, and the rate limits; fix what differs from design.md

## Workflow follow-up

- Archive the change and update its entry in the milestone list in docs/openspec/README.md.
