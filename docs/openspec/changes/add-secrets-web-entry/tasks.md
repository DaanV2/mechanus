# Tasks

## 1. Web entry

- [x] 1.1 Resolve the open questions in design.md and split the tasks below accordingly
- [x] 1.2 Store provider settings in secret storage and apply them without a restart, server configuration first; verify with tests
- [x] 1.3 Add Hue bridge discovery and pairing; verify with tests against a pretend bridge
- [x] 1.4 Add the service and handler with their permission checks; verify with component tests and a business rule scenario that no response holds a secret
- [x] 1.5 Log who saved, paired or removed which integration at `Info`, without secrets
- [x] 1.6 Add the page with the manual and guided setup; verify with a Playwright test
- [x] 1.7 Document it in docs/configuration/integrations
- [x] 1.8 Run the server and client checks of CLAUDE.md and fix every reported issue

## 2. Real hardware

- [ ] 2.1 Pair a real bridge from the page by pressing its button. Finding it over mDNS and the refusal before the button is pressed are checked

## 3. After connecting

- [ ] 3.1 Send the active scene to an integration that was just connected: until the next scene or variant change its lights and devices keep what they had, and an MQTT instruction that had not reached the old broker is lost; verify with a test

## Workflow follow-up

- Record anything deferred in an open change.
- Archive the change and update the milestone list in docs/openspec/README.md.
