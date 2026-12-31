# Tasks

## 1. Input before the client has started

- [x] 1.1 Confirm why the admin page tests time out under load; verify with a test that interacts while the client's scripts are held back
  - Confirmed: with the scripts held back, the invites and devices forms submitted natively and reloaded the page, and a click on "Create account" was lost. Text typed in the login form survived
- [x] 1.2 Keep controls unusable until the page works, or make the tests wait for that, depending on the cause; verify by running the Chromium tests five times, each on a fresh server
  - The root layout keeps every control disabled until the client has started. The other failures had their own causes, see groups 6, 7 and 11 of `fix-known-small-issues`. Verified with seven full runs, each on a fresh server
- [x] 1.3 Check whether the one-off Firefox failures of the token tests have this cause; verify by repeating them in Firefox and WebKit together on a fresh server
  - The error of those failures was not captured, so the cause stays unknown. 80 repeats of the token tests in Firefox and WebKit on one fresh server passed

- [ ] 1.4 Find why the three battle map and info board tests of the proposal fail on CI, starting with the screenshots and traces of the report; verify with repeated CI runs

## 2. Login pages

- [x] 2.1 Restore the session on the login, signup and master login pages before showing the form; verify with a Playwright test that has only a refresh token
  - Verified by tests/browser/general/startup.spec.ts

## Workflow follow-up

- Archive this change and update the milestone list in docs/openspec/README.md.
