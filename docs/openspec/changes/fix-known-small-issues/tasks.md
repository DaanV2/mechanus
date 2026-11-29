# Tasks

## 1. Development setup

- [ ] 1.1 Let uploads work with the root `docker-compose.yaml` without changing the committed examples; verify by uploading an asset
- [ ] 1.2 Exclude `client/src/proto/` from eslint; verify `just client lint` leaves the files unchanged

## 2. Client

- [ ] 2.1 Reproduce the nav bar showing "Login" on `/users/invites/`; fix it with a Playwright test, or note that it can't be reproduced
- [ ] 2.2 Run `just client lint` and `npm run check` in client/ and fix every reported issue

## Workflow follow-up

- Record anything deferred in an open change, then archive this one and update the milestone list in docs/openspec/README.md.
