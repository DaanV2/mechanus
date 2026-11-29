# Tasks

## 1. Playwright

- [ ] 1.1 Raise the worker count in CI and verify the suite stays stable over repeated runs
- [ ] 1.2 Remove the `dependencies` of the mobile projects; verify the suite passes
- [ ] 1.3 Cache the browser install; verify a second run restores it

## 2. Docker

- [ ] 2.1 Decide whether a native arm64 runner is worth the manifest merge step; implement it and verify the multi-arch image, or record why not

## 3. Release build

- [ ] 3.1 Give the release build check its own Go cache; verify in CI by running the workflow twice on a branch that the second run restores it, and record the job duration and the cache size
- [ ] 3.2 Shorten `npm ci` in the GoReleaser hook (for example `--prefer-offline --no-audit --no-fund`); keep it only if the CI timing improves
- [ ] 3.3 Decide whether `cd.yaml` should restore the release cache, weighing faster releases against publishing binaries built from a cache
- [ ] 3.4 Keep the Actions cache within GitHub's limit so entries are not evicted before they are used (for example fewer or smaller Go and Docker caches)

## Workflow follow-up

- Record anything deferred in an open change, then archive this one and update the milestone list in docs/openspec/README.md.
