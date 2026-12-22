# Tasks

## 1. Access

- [x] 1.1 Let GMs delete any campaign (`canDelete`); verify with tests that a GM who isn't the owner can and a plain member can't
- [x] 1.2 Refuse the `device` role in `SetRoles`; verify with a test
- [x] 1.3 Make client role checks follow the hierarchy (replace the `includes('admin')` matches with one helper); verify with a test
- [x] 1.4 Run `just server lint`, `just server test`, `just client lint` and `npm run check`, and fix every reported issue

## Workflow follow-up

- Archive the change, syncing its delta specs, and remove it from docs/openspec/README.md.
