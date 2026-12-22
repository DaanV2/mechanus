# Design

## Context

Measured on 2026-12-22 from recent `⚙️ CI` runs.

| Part | Time |
| --- | --- |
| Full run, ready PR or `main` | 9 to 13 minutes |
| Critical path: proto, default Docker build, Playwright | 13 s, 112 to 164 s, 322 to 504 s |
| Playwright tests themselves (232 tests, one job) | 4.7 minutes |
| Multi-arch Docker build | 192 to 251 s |
| Server build and test on Windows | 146 to 252 s |
| `npm ci` in client jobs (downloads every Playwright browser) | 59 to 106 s |

Other findings:

- Every job runs for every change, including documentation-only pull requests.
- `ci.yaml` has no `concurrency`, so a new push leaves the old run going.
- The `main` ruleset requires 9 checks by exact name. Docker, release build, proto, OpenSpec and docs site checks are not among them.
- A job skipped at the caller never reports its child checks (run 50942482744), so conditional jobs would leave a pull request waiting forever on the current ruleset.
- The Actions cache holds 10.8 GB of a 10 GB limit.
- Nothing checks that the committed generated code matches the `.proto` files.

## Goals / Non-Goals

**Goals:**

- Faster feedback on pull requests without fewer checks before merge.
- One required check that reports every result and blocks the pull request.
- Jobs run only when something they check has changed.

**Non-Goals:**

- Changing the release (`cd.yaml`), release drafter or labeler workflows.
- A merge queue: GitHub offers it only for organisation-owned repositories.

## Decisions

### Job graph

```text
changes ─┬─ proto
         ├─ workflows (actionlint)
         ├─ server:  lint, build & test × 3 OS, database × 2
         ├─ client:  lint, build & test × 3 OS
         ├─ docker (amd64) ── e2e × 3 shards
         ├─ docker multi-arch
         ├─ release build
         ├─ openspec
         └─ docs site
                        └──► ✅ PR gate  (needs all of the above)
```

Jobs no longer wait for `proto`: it gates the merge through the PR gate instead.

### Workflow layout

The job graph above is what `pr.yaml` and `nightly.yaml` run. Three thin entry workflows decide what runs; the jobs themselves live once, in reusable workflows (`workflow_call`). Steps repeated inside jobs become composite actions, as reusable workflows can only share whole jobs.

| Entry workflow | Trigger | Runs |
| --- | --- | --- |
| `pr.yaml` (replaces `ci.yaml`) | pull request | what the changed paths need, then `✅ PR gate` |
| `main.yaml` | push to `main` | the reduced set below |
| `nightly.yaml` | schedule, `workflow_dispatch` | everything |

| Reusable workflow | Inputs |
| --- | --- |
| `changes.yaml` | none; outputs one boolean per area |
| `proto-checks.yaml` | |
| `server-checks.yaml` | OS list, lint, databases |
| `client-checks.yaml` | OS list, lint |
| `docker-checks.yaml` | default build, multi-arch |
| `integration-tests.yaml` | shard count |
| `release-checks.yaml` | |
| `openspec-checks.yaml` | |
| `docs-site.yaml` (from `pages.yaml`) | upload the site; also called by `pages.yaml` |
| `workflow-checks.yaml` (`actionlint`) | |

| Composite action in `.github/actions/` | Does |
| --- | --- |
| `setup-go` | Go from `server/go.mod`, with its cache |
| `setup-node` | Node and `npm ci` for a folder, with or without install scripts and browsers |
| `check-summary` | the summary step, used by all three entry workflows |

The block step and the `✅ PR gate` job stay in `pr.yaml`: a job inside a reusable workflow reports as `caller / job`, and the required check should keep one plain name.

### Reduced checks on `main`

This relies on the gate binding every merge. It does not today: the admin role bypasses the whole ruleset, and the owner's own pull requests are merged without the required approval, so their checks do not bind either. Task 1.4 therefore moves the required check and the up-to-date rule to a ruleset without bypass. With only squash merges, what lands on `main` is then what the pull request tested. `main` repeats a smoke set, about 3 minutes (estimate):

- proto drift check
- server build and test on Linux
- client build on Linux
- default Docker build, which writes the cache pull requests read

No lint, Playwright, database matrix, Windows, macOS, multi-arch or release build. Pull requests can only read caches that `main` wrote, so a push that changes `server/go.sum`, a `package-lock.json` or the `Dockerfile` also runs the jobs that write the affected caches. `pages.yaml` still builds and deploys the docs on `main`.

`nightly.yaml` runs everything. It is the safety net for a wrong path filter or a ruleset bypass, finds new advisories with `govulncheck`, and refreshes the caches. A failed run opens or updates an issue: GitHub only notifies whoever last changed the schedule.

### PR gate

One job, last in `pr.yaml`, and the only required check.

- `needs` every job, including `changes`, with `if: always()`. A required job that is skipped counts as passing, so no other condition is safe.
- **Summary step**: lists this run's jobs through the API (`actions: read`), so each OS and database has its own row. Skipped jobs are left out. Failed and cancelled jobs are listed first, then successful ones, in `$GITHUB_STEP_SUMMARY`.
- **Block step**: takes the verdict from `needs`, not from the API list. It fails when any result is `failure` or `cancelled`, or when `changes` did not succeed. `skipped` is ignored.

This reads "filtering out failed" in the request as "filtering out skipped".

### Change detection

`changes.yaml` sets one boolean per area, for `pr.yaml` and for the cache jobs in `main.yaml`. When detection cannot tell, everything is true.

| Changed path | Runs |
| --- | --- |
| `.github/workflows/**`, `.github/actions/**`, `.justfile` | everything |
| `CLAUDE.md`, `AGENTS.md`, `.claude/**`, `.agents/**`, `.vscode/**`, `.github/` outside `workflows/` and `actions/`, `docker/**`, `docker-compose.yaml`, `.gitignore`, `.gitattributes`, `.editorconfig` | nothing |
| any path not listed here | everything |
| `shared/proto/**`, `buf*.yaml` | proto, server, client, docker, e2e, release |
| `server/**`, `go.work*` | server, docker, e2e, release |
| `client/**` | client, docker, e2e, release |
| `server/proto/**`, `client/src/proto/**` | proto (drift check) |
| `server/cmd/**`, `server/infrastructure/**`, `docs/**` without `docs/openspec/**` | docs site |
| `docs/examples/**` | server (`battlemap_test.go` reads it), docker, e2e (the test compose files mount it) |
| `tests/**` | docker, e2e |
| `Dockerfile`, `.dockerignore` | docker, multi-arch, e2e |
| `server/go.mod`, `server/go.sum`, `client/package*.json` | multi-arch |
| `.goreleaser.yaml`, `LICENSE`, `README.md` | release |
| `docs/openspec/**` | openspec |

### OpenSpec and docs site

The gate cannot wait on another workflow, so both checks become reusable workflows called from `pr.yaml`. `pages.yaml` calls `docs-site.yaml` on `main` and deploys the result. The `pages` concurrency group moves to the deploy job.

### Speed

In order of expected payoff:

1. Split Playwright into 3 shards, each with its own server, and merge the reports. Remove the `dependencies` of the mobile projects first. `workers` is already `100%`.
2. Skip jobs by path.
3. Cancel superseded pull request runs (`concurrency` per pull request, never on `main`).
4. `npm ci --ignore-scripts` in jobs that need no browser, and a cached install of only the needed browsers elsewhere. The client tests' `webServer` should stop rebuilding what the compile step built.
5. Start jobs without waiting for `proto`.

Estimates, not measurements:

| Pull request | Now | After |
| --- | --- | --- |
| OpenSpec only | 9 to 13 min | about 1 min |
| Documentation only | 9 to 13 min | about 2 min |
| Client or server | 9 to 13 min | 5 to 6 min |
| Workflows or proto (everything) | 9 to 13 min | about 6 min |

Below about 5 minutes, the multi-arch build and the Windows server tests are the next limits.

### Quality

- Required before merge: everything that runs, including Docker, release build, proto, OpenSpec and docs site.
- New: generated proto code is checked (`buf generate`, then `git diff --exit-code`), with plugin versions pinned as in `server/go.mod` and `buf.gen.yaml`.
- New: `actionlint` on workflow changes.

### Migration order

1. Add the PR gate next to the current checks, keeping the calling jobs' names, which the ruleset matches.
2. A maintainer creates a second ruleset for `main` with no bypass actors, requiring `✅ PR gate` and an up-to-date branch, and removes the 9 checks from the current one. The review rule stays there, so the owner can still bypass the review, but not the gate.
3. Only then make jobs conditional.

## Risks / Trade-offs

- [A path filter misses a dependency] → nightly full run; unknown cases run everything.
- [GitHub disables schedules in a public repository after 60 days without activity] → re-enable `nightly.yaml` after a quiet period.
- [A break on `main` outside the smoke set shows up only the next night, possibly after a release was cut from it] → run `nightly.yaml` by hand before publishing a release.
- [Sharding exposes tests that depend on each other] → each shard has its own server; verify over repeated runs.
- [Browser caches grow a full Actions cache] → shrink the Go and Docker caches in the same step.
- [A draft's green gate satisfies the ruleset right after "ready for review", before the new run reports] → see Open Questions.
- [About 20 jobs per full run, and several pull requests at once, can queue: GitHub limits concurrent jobs per account, macOS more tightly (20 and 5 on the Free plan)] → check queue times after sharding; the estimates assume no queueing.

## Open Questions

1. **Drafts.** Run the same checks on drafts (recommended: free on a public repository, superseded runs are cancelled, a draft's gate is then a real result, and the `ready_for_review` trigger is no longer needed), or keep skipping Docker, release and e2e there and make the gate fail on drafts? Either way, a gate must never pass on a draft that skipped checks.
2. **Windows, macOS, multi-arch and release build.** Keep them on pull requests, filtered by path (recommended: they run in parallel, so moving them saves little time and lowers quality), or run them only in `nightly.yaml`?
3. **Native arm64 runner** for the multi-arch build (task 4.1).
4. **Release cache in `cd.yaml`** (task 5.3).
5. **Up-to-date branches.** The ruleset requires a branch to be up to date before merging, so each merge makes every other open pull request run CI again. Turning that off (maintainer) saves those runs, but lets untested combinations reach `main`, where only the smoke set and the nightly run would catch them. The reduced `main` relies on this rule, so keeping it on is recommended.
