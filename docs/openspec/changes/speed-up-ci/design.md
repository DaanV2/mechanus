# Design

## Context

Measured on 2026-12-22 from recent `⚙️ CI` runs.

| Part | Time |
| --- | --- |
| Full run, ready PR or `main` | 9 to 13 minutes |
| Critical path: Playwright waits for the whole Docker workflow, so for the multi-arch build (248 s), then runs | 250 to 270 s, 322 to 504 s |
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

```mermaid
flowchart LR
  changes["changes"] --> jobs
  subgraph jobs["jobs"]
    proto["proto"]
    workflows["workflows (actionlint)"]
    server["server: lint, build &amp; test × 3 OS, database × 2"]
    client["client: lint, build &amp; test × 3 OS"]
    docker["docker (amd64)"] --> e2e["e2e × 3 shards"]
    multiarch["docker multi-arch (e2e does not wait for it)"]
    release["release build"]
    openspec["openspec"]
    site["docs site"]
  end
  jobs -->|"needs all of them"| gate["✅ PR gate"]
```

Jobs no longer wait for `proto`: it gates the merge through the PR gate instead.

### Workflow layout

Two thin entry workflows decide what runs; the jobs themselves live once, in reusable workflows (`workflow_call`). Steps repeated inside jobs become composite actions, as reusable workflows can only share whole jobs. There are no script files: the logic sits in the workflow that uses it.

| Entry workflow | Trigger | Runs |
| --- | --- | --- |
| `pr.yaml` (replaces `ci.yaml`) | pull request, or by hand (runs everything) | what the changed paths need, then `✅ PR gate` |
| `main.yaml` | push to `main` | the reduced set below |

| Reusable workflow | Inputs |
| --- | --- |
| `changes.yaml` | none; outputs one boolean per area |
| `gate.yaml` | the caller's `needs` as JSON; writes the summary and fails on a failed check |
| `proto-checks.yaml` | |
| `server-checks.yaml` | OS list, lint, databases |
| `client-checks.yaml` | OS list, lint |
| `docker-checks.yaml` | |
| `docker-multiarch.yaml` | |
| `e2e-tests.yaml` | |
| `release-checks.yaml` | |
| `openspec-checks.yaml` | |
| `docs-site.yaml` (from `pages.yaml`) | upload the site; also called by `pages.yaml` |
| `workflow-checks.yaml` (`actionlint`) | |

| Composite action in `.github/actions/` | Does |
| --- | --- |
| `setup-go` | Go from `server/go.mod`, with its cache |
| `setup-node` | Node and `npm ci` for a folder, without install scripts, plus the browsers asked for |

### Reduced checks on `main`

The ruleset requires an up-to-date branch and only squash merges, so what lands on `main` is what the pull request tested.

- proto drift check
- server build and test on Linux
- client build on Linux
- default Docker build, which writes the cache pull requests read

No lint, Playwright, database matrix, Windows, macOS, multi-arch or release build. Pull requests can only read caches that `main` wrote, so a push that changes `server/go.sum`, a `package-lock.json` or the `Dockerfile` also runs the jobs that write the affected caches. `pages.yaml` still builds and deploys the docs on `main`.

There is no scheduled run: it was more than this project needs. A wrong path filter or a new advisory therefore shows up at the next pull request that runs the job, or when `pr.yaml` is started by hand.

### PR gate

The last job of `pr.yaml`, and the only required check. It calls `gate.yaml`, so it reports as `✅ PR gate / 🚦 Verdict` and needs no checkout and no permissions.

- `needs` every job, including `changes`, with `if: always()`. A required job that is skipped counts as passing, so no other condition is safe.
- **Summary step**: one row per calling job, from `toJSON(needs)`; a job that runs on several platforms is one row. Skipped jobs are left out. Failed and cancelled jobs are listed first, then successful ones.
- **Block step**: fails when any result is `failure` or `cancelled`, or when `changes` did not succeed. `skipped` is ignored.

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
| `server/**/*.go`, `server/go.mod`, `docs/**` without `docs/openspec/**` | docs site (which alone checks the sections generated from Go comments) |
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

1. Split Playwright into 3 shards, each with its own server, and merge the reports. Remove the `dependencies` of the mobile projects first. `workers` is `2` on CI, where the screenshot tests don't fit their time limit with a worker per core.
2. Skip jobs by path.
3. Cancel superseded pull request runs (`concurrency` per pull request, never on `main`).
4. `npm ci --ignore-scripts`, and an install of only the browsers a job needs. Browsers are not cached: the Actions cache is already full. The client tests' `webServer` should stop rebuilding what the compile step built.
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
- New: generated proto code is checked (`buf generate`, then `git diff --exit-code`); `buf.gen.yaml` runs the Go plugins with `go tool`, at the versions in `server/go.mod`.
- New: `actionlint` on workflow changes.

### Migration order

The gate and the path filters land in one pull request. The maintainer swaps the required checks just before merging it:
1. The pull request shows `✅ PR gate` green.
2. A maintainer replaces the 9 required checks in the `main` ruleset with `✅ PR gate / 🚦 Verdict`, and merges.

## Risks / Trade-offs

- [A path filter misses a dependency] → unknown paths run everything; `pr.yaml` can be started by hand.
- [Without a scheduled run, caches and advisories are only refreshed by pull requests and dependency changes] → accepted; `release-assets` builds everything from scratch.
- [Sharding exposes tests that depend on each other] → each shard has its own server; verify over repeated runs.
- [The proto check generates the TypeScript code with a remote buf.build plugin, which limits unauthenticated calls] → re-run; add a `BUF_TOKEN` if it recurs.
- [A draft's green gate satisfies the ruleset right after "ready for review"] → drafts run the same checks, so their result is a real one.
- [About 20 jobs per full run, and several pull requests at once, can queue: GitHub limits concurrent jobs per account, macOS more tightly (20 and 5 on the Free plan)] → check queue times after sharding; the estimates assume no queueing.

## Open Questions

Decided on 2026-12-22: drafts run the same checks as ready pull requests, and Windows, macOS, multi-arch and release builds run on pull requests when their paths change.

1. **Native arm64 runner** for the multi-arch build (task 4.1).
2. **Release cache in `cd.yaml`** (task 5.3).
3. **Up-to-date branches.** The ruleset requires a branch to be up to date before merging, so each merge makes every other open pull request run CI again. Turning that off (maintainer) saves those runs, but lets untested combinations reach `main`, where only the smoke set would catch them. The reduced `main` relies on this rule, so keeping it on is recommended.
