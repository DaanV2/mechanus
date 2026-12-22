# Tasks

## 1. Player view

- [ ] 1.1 Derive per-user screen state in the screen driver; verify hidden / fogged entities are never sent with tests
- [ ] 1.2 Support the `players` target override; verify with tests
- [ ] 1.3 Build the player route in the client; verify with a Playwright test
- [ ] 1.8 Carry the map tools (ping, ruler), the own view and "Follow table" of the screen view over to the player route; players use `/views/devices/?device=players` until then
- [ ] 1.6 Settle whether map images are masked under fog and, if so, build it; verify with tests
- [ ] 1.7 Settle whether shared assets are kept from players, for hidden journal images, and if so build it; verify with tests
- [ ] 1.4 Run `just server lint` and `just server test` and fix every reported issue
- [ ] 1.5 Run `just client lint` and `npm run check` in client/ and fix every reported issue

## Workflow follow-up

- Archive the change and update its entry in the milestone list in docs/openspec/README.md.
