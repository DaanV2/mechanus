# Tasks

## 1. Wake lock

- [ ] 1.1 Acquire a Screen Wake Lock in the device view when in a secure context and re-acquire on `visibilitychange`; verify on an HTTPS setup
  - Implemented (`client/src/lib/devices/wake-lock.ts`) and covered by `client/tests/pages/views/devices/wake-lock.gui.ts` with a faked API. On `localhost`, headless Edge and Firefox granted the real lock and released it when the view was left.
  - Still to verify: an HTTPS setup on a real device, where the screen stays on and the lock returns after hiding and showing the page.
- [ ] 1.2 Add the plain-HTTP fallback; verify a TV over plain HTTP stays awake past its sleep timeout
  - Implemented: a bundled clip plays behind the page. Headless Chromium, Edge and Firefox play and rewind it on an insecure origin.
  - Still to verify: a TV over plain HTTP past its sleep timeout. Also a tablet, including an iPad (iOS 17.4 or later for the WebM clip) after one tap; Safari was not tested at all.
- [x] 1.3 Run `just client lint` and `npm run check` in client/ and fix every reported issue

## Workflow follow-up

- Archive the change and update its entry in the milestone list in docs/openspec/README.md.
