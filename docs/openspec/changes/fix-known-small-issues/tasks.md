# Tasks

## 1. Development setup

- [x] 1.1 Let uploads work with the root `docker-compose.yaml` without changing the committed examples; verify by uploading an asset
- [x] 1.2 Exclude `client/src/proto/` from eslint; verify `just client lint` leaves the files unchanged

## 2. Client

- [x] 2.1 Reproduce the nav bar showing "Login" on `/users/invites/`; fix it with a Playwright test, or note that it can't be reproduced
  - Cause: the pages are prerendered with the bar of a logged out user, so "Login" showed until the client had started. The bar now shows neither until the session is restored. Also fixed: the admin and GM pages sent a user with only a refresh token to the login page
- [x] 2.2 Run `just client lint` and `npm run check` in client/ and fix every reported issue

## 3. Unused storage code

- [x] 3.1 Decide per item whether to remove it or keep it for a planned user: `state.ScreenStorage`, `storage.FileStorage`, the client storage `getItem` / `setItem`; fix `FileStorage.Delete` if it stays; verify with `just server checks`, `just client lint` and `npm run check`
- [x] 3.2 Make docs/configuration/database.md, docs/configuration/config-file.md and docs/getting-started/binaries.md match what is stored in the state folder; verify against the code

## 4. Server

- [x] 4.1 Stop the server with a non-zero exit when listening fails; verify with a unit test that starts a second server on a taken port
- [x] 4.2 Run `just server lint`, `just server test`, `just server vet` and `just server vulncheck` and fix every reported issue

## 5. Found while extending observability

- [ ] 5.1 Make concurrent writes on SQLite wait instead of failing with `SQLITE_BUSY`; verify with an integration test that writes in parallel on the sqlite backend
  - Seen in full local runs with one Playwright worker per core (28): 8 to 25 `SQLITE_BUSY` answers a run, mostly on login and creating users, after waits of about 7s. None with 7 workers. With `?_pragma=busy_timeout(30000)&_pragma=journal_mode(WAL)&_txlock=immediate` on the DSN there were none with 28 workers either
  - Applied: transactions take the write lock when they start, and writes wait up to 30s. server/tests/integration/infrastructure/concurrent_writes_test.go failed on 2 of its 3 specs before; left to confirm: it passes with the fix
- [ ] 5.2 Let the client call the server on the port it was served from, keeping `vite dev` working; verify by running the server on another port and logging in
- [ ] 5.3 Log a failed campaign update / delete / player change, password reset and role change once: the handlers log the error that the logging interceptor logs again; verify like `failed_calls_test.go`

## 6. Found while adding fog of war

- [x] 6.1 Find why the Playwright test `a wrong code is refused` (tests/browser/general/admin/devices.spec.ts) failed once in a full local Chromium run and passed alone, and fix it; verify with repeated full runs
  - The pairing form could be submitted before the client had started, which reloaded the page
- [x] 6.2 Find why `admin creates an account with roles` (tests/browser/general/admin/accounts.spec.ts) failed once filling the create dialog in a full local run on a reused server and passed on a fresh one. It later also failed on a freshly started server, in two browsers of one run: in Chromium filling the create dialog, in Firefox waiting for the "has been created" status, and passed in both when rerun alone; verify with repeated full runs
  - A click on "Create account" before the client had started was lost. The missing status came with one worker per core, which overloads the machine; local runs now use one per four cores
- [x] 6.3 Find why `a revoked invite can't be used` (tests/browser/general/admin/invites.spec.ts) timed out once with several workers, and fix it; verify with repeated full runs. Seen again on Desktop WebKit and Mobile Safari in parallel local runs on Windows (found while moving the screens out of `engine`, where the code before that change failed the same way)
  - Two causes: submitting before the client had started, and "Create invite" moving under the click when the campaign names loaded and widened the list next to it, which wraps on a narrow screen
- [x] 6.4 Let `a device can be bound to a target` (tests/browser/general/admin/devices.spec.ts) wait for the bind to be answered before it reloads, which cancelled it; verified with 20 repeats per browser

## 7. Found while adding the info board, and the business rule tests

- [x] 7.1 Find why `a player manages their characters` (tests/browser/general/campaigns/characters.spec.ts) timed out once on Desktop Firefox in a parallel local run and passed alone, and fix it; verify with repeated full runs
  - No cause in the test or the app: one worker per core overloads the machine. Local runs now use one per four cores
- [x] 7.2 Find why `players can't manage the campaign, but can leave it` (tests/browser/general/campaigns/campaign-management.spec.ts) timed out once on Desktop WebKit in a parallel local run (31s, normally 1s) and fix it; verify with repeated full runs
  - As 7.1
- [x] 7.3 Find why `a revoked session is logged out` (tests/browser/general/user/session.spec.ts) failed once on Mobile Safari in a parallel local run and passed when repeated alone, and fix it; verify with repeated full runs
  - `signup` returned while the profile page was still loading, so the next navigation aborted its requests, which the browser logs. `login` and `signup` now wait for the page

## 8. Found while merging campaign sessions

- [x] 8.1 Remove the unused `campaign_id` from scene files (`scenes.Config`, `ConfigStore` for packs, docs and specs that mention it); verify with the server tests

## 9. Found while moving to SvelteKit 3

- [ ] 9.1 Replace `{@const}`, the legacy `export let` in `error-message.svelte` and the `class:` directive in the docs layout; verify `npm run check` reports no warnings in client/ and docs/site/

## 10. Found while testing the admin account check

- [x] 10.1 Create the admin account when there are users but none is an admin: `UserRepository.Find` passes its query to GORM's `Model`, which ignores the roles. An admin with other roles too must still count, and a taken username must not stop the server from starting; verify with the specs in server/tests/component/application/initialization/admin_test.go

## 11. Found while refactoring the Playwright tests

- [x] 11.1 Find why these failed in a parallel local run and passed five times per browser with two workers: `a device pairs with a code` (Desktop Firefox), `an admin grants the gm role` (Desktop WebKit), and `goes on with a new token` (Mobile Safari, timed out logging in); verify with repeated full runs
  - Overload as in 7.1, and input before the client had started
- [x] 11.2 Find why `a new player creates their account with an invite link` (tests/browser/general/admin/invites.spec.ts) fails on Mobile Safari in parallel local runs on SQLite, before and after the shared helpers; verify with repeated full runs
  - The click on "Create invite" missed, as in 6.3
- [ ] 11.3 Share the setup of the component tests (users and their contexts, calling a handler) in `server/tests/util`; verify with `just server test` and `just server lint`
- [x] 11.4 Let `follows nothing while its tab is hidden` wait for the read after the new entry before it hides the tab, as a read still going on showed the entry revealed next; verified with 20 repeats per browser
- [x] 11.5 `lists the character journals of a campaign` (tests/browser/general/campaigns/journals.spec.ts) fails about 1 in 7 repeats, mostly on Desktop WebKit, also before the shared helpers: the browser logs an error when the journals page closes its updates WebSocket before it is connected. Let `follow` not do that, or allow the error in the test; verify by repeating it 10 times per browser
  - `follow` closes a connection that is still being opened only once it is open. Verified with 10 repeats per browser
- [x] 11.6 Find why `a revoked session is logged out` (tests/browser/general/user/session.spec.ts) failed on Desktop Firefox with an error logged on the profile page; verify with repeated runs
  - As 7.3
- [ ] 11.7 The battle map screenshot tests are close to the 30 second limit on CI, which renders in software about 4 times slower than a local machine. Find a cheaper way to read their colours (e.g. a smaller canvas or rendering only on change); verify by comparing the test times of CI runs. On a slow runner they pass the limit: in run 52842491273 the token drag took 33.7s and the fog polygon test 35.0s, against about 20s and 18s in passing runs. Done so far: an idle map was redrawn every frame, about 6 cores with software rendering, and now only changes are drawn; locally the file went from 1.5 minutes to 41 s. Left: compare CI times
- [ ] 11.8 Find why `the GM decides who may move a token and can freeze movement` (tests/browser/browsers/chromium/battlemap.spec.ts) fails at "by the token going back once control is taken away", and fix it; verify with repeated CI runs. Seen on CI in runs 51617845871 and 52842491273. In the second the server refused the move, but the failure screenshot shows the player's map panned two cells with "Follow table" offered: the drag also panned the player's own camera. Cause, reproduced and fixed: Pixi only knows where new objects are once they were drawn, so a press between a rebuild (here the one for the lost control) and the next frame missed the token and panned the map; a rebuild now draws right away (test `a token can be dragged as soon as the map is redrawn`). The reproduction sends no move, so the refusal seen in that run was probably the one of the lock step; its server logs were not checked. Left: verify with repeated CI runs
- [ ] 11.9 A new screen state that arrives while a token is dragged or the map is panned rebuilds the view and re-attaches the controls, which drops the gesture without a word (`ScreenRenderer.build` in client/src/lib/2d/screen-renderer.ts). Keep it, or put the rebuild off until the pointer is up; verify with a Playwright test that changes the scene mid-drag
- [ ] 11.10 `a paired screen does what its touch mode allows` (tests/browser/browsers/chromium/battlemap.spec.ts) reached the 30 second limit once on CI, where earlier failures in its serial file had left it a single attempt; it takes 10 seconds locally and passed 4 of 4 repeats on the same code. Verify by comparing its times in CI runs

- [ ] 11.11 Build invite links and their QR code on an address other devices can reach, as the devices page does (`client/src/lib/devices/connect-urls.ts`; `ListAddresses` is for admins only, GMs make invites too); verify with a Playwright test on `localhost`

## 12. Found while planning secret storage

- [ ] 12.1 Keep secrets from environment variables (MQTT and admin passwords, Hue app key, database DSN) out of the files `mechanus config save` and a first start write (mark them with `config.NeverSave`, as `secrets.key` is); verify with a test that runs `config save` with them set

## Workflow follow-up

- Record anything deferred in an open change, then archive this one and update the milestone list in docs/openspec/README.md.
