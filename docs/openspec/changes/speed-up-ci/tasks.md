# Tasks

## 1. PR gate

- [ ] 1.1 Add the `✅ PR gate` job (summary step as the `check-summary` composite action, then block step) next to the current checks; verify on a branch that a failed, a cancelled and a skipped job are each treated as designed
- [ ] 1.2 Decide how drafts are handled (design.md, question 1); verify that a pull request cannot merge on the draft's gate right after "ready for review"
- [ ] 1.3 Call the OpenSpec and docs site checks from `ci.yaml` (renamed to `pr.yaml` in 2.4), with the docs build in `docs-site.yaml` that `pages.yaml` also calls; keep the Pages deploy on `main` and move the `pages` concurrency group to it
- [ ] 1.4 Maintainer: replace the 9 required checks in the `main` ruleset with `✅ PR gate`

## 2. Conditional jobs

- [x] 2.1 Decide what stays on pull requests (design.md, question 2)
- [ ] 2.2 Add the `changes` job with the path map in design.md; verify with a documentation, client, server and workflow change
- [ ] 2.3 Add the `setup-go` and `setup-node` composite actions and the reusable workflow inputs in design.md
- [ ] 2.4 Split `ci.yaml` into `pr.yaml`, `main.yaml` (reduced set) and `nightly.yaml` (everything); verify a dependency change on `main` still writes the caches pull requests read
- [ ] 2.5 Cancel superseded pull request runs; stop jobs waiting on `proto`; add `reopened` to the pull request triggers
- [ ] 2.6 Add the generated proto code check and `actionlint`
- [x] 2.7 Update the "CI layout" notes in CLAUDE.md and `docs/development.md`

## 3. Playwright and npm

- [ ] 3.1 Remove the `dependencies` of the mobile projects; verify the suite passes
- [ ] 3.2 Shard the suite over 3 jobs with merged reports; verify it stays stable over repeated runs, and check job queue times
- [ ] 3.3 Install only the browsers a job needs, without caching them (the Actions cache is full); verify in CI
- [x] 3.4 Stop the client tests' `webServer` rebuilding the app

## 4. Docker

- [ ] 4.1 Decide whether a native arm64 runner is worth the manifest merge step; implement it and verify the multi-arch image, or record why not

## 5. Release build

- [x] 5.1 Give the release build check its own Go cache; verify in CI by running the workflow twice on a branch that the second run restores it, and record the job duration and the cache size. Measured on 2026-11-29: empty cache 8m10s ([run](https://github.com/DaanV2/mechanus/actions/runs/46300634739)), restored cache 2m02s with the binaries compiled in 10s ([run](https://github.com/DaanV2/mechanus/actions/runs/46301429583)), 6m15s before the change; the cache is 992 MiB
- [ ] 5.2 Shorten `npm ci` in the GoReleaser hook, 52s of the 2m02s (for example `--prefer-offline --no-audit --no-fund`); keep it only if the CI timing improves
- [ ] 5.3 Decide whether `cd.yaml` should restore the release cache, weighing faster releases against publishing binaries built from a cache
- [ ] 5.4 Keep the Actions cache within GitHub's limit so entries are not evicted before they are used (for example fewer or smaller Go and Docker caches); the docs site job can also save the Go cache the server jobs share, before they do)

## Workflow follow-up

- Record anything deferred in an open change, then archive this one and update the milestone list in docs/openspec/README.md.
