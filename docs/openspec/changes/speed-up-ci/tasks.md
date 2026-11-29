# Tasks

## 1. Playwright

- [ ] 1.1 Raise the worker count in CI and verify the suite stays stable over repeated runs
- [ ] 1.2 Remove the `dependencies` of the mobile projects; verify the suite passes
- [ ] 1.3 Cache the browser install; verify a second run restores it

## 2. Docker

- [ ] 2.1 Decide whether a native arm64 runner is worth the manifest merge step; implement it and verify the multi-arch image, or record why not

## Workflow follow-up

- Record anything deferred in an open change, then archive this one and update the milestone list in docs/openspec/README.md.
