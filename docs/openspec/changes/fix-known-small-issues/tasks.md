# Tasks

## 1. Development setup

- [ ] 1.1 Let uploads work with the root `docker-compose.yaml` without changing the committed examples; verify by uploading an asset
- [ ] 1.2 Exclude `client/src/proto/` from eslint; verify `just client lint` leaves the files unchanged

## 2. Client

- [ ] 2.1 Reproduce the nav bar showing "Login" on `/users/invites/`; fix it with a Playwright test, or note that it can't be reproduced
- [ ] 2.3 Call the server the page was loaded from instead of port 8080, keeping `npm run dev` working; verify by running the server on another port
- [ ] 2.2 Run `just client lint` and `npm run check` in client/ and fix every reported issue

## 3. Unused storage code

- [ ] 3.1 Decide per item whether to remove it or keep it for a planned user: `state.ScreenStorage`, `storage.FileStorage`, the client storage `getItem` / `setItem`; fix `FileStorage.Delete` if it stays; verify with `just server checks`, `just client lint` and `npm run check`
- [ ] 3.2 Make docs/configuration/database.md, docs/configuration/config-file.md and docs/getting-started/binaries.md match what is stored in the state folder; verify against the code

## 4. Server

- [ ] 4.1 Stop the server with a non-zero exit when listening fails; verify with a unit test that starts a second server on a taken port
- [ ] 4.2 Run `just server lint`, `just server test`, `just server vet` and `just server vulncheck` and fix every reported issue

## Workflow follow-up

- Record anything deferred in an open change, then archive this one and update the milestone list in docs/openspec/README.md.
