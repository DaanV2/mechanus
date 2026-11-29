---
name: pr-creation
description: Use this whenever the user asks to open, create, or ship a pull request for this repo (mechanus) — phrases like "open a PR", "create a pull request", "ship this branch", "put this up for review", or "make a PR for these changes" should all trigger it, even if the user doesn't say "draft". The hard rule this skill enforces is that every PR it creates is opened as a draft (`gh pr create --draft`) unless the user explicitly says to open it ready for review — never assume readiness on the user's behalf.
---

# Creating pull requests for mechanus

Opening a PR notifies reviewers and kicks off CI across multiple workflows (`checks.yaml`, `client-checks.yaml`, `server-checks.yaml`, `proto-checks.yaml`, `docker-checks.yaml`, `integration-tests.yaml`). That's enough of a public, hard-to-undo action that this repo's convention is: **every PR starts as a draft**. A draft still runs CI and lets reviewers see the diff, but it signals "not ready yet" and avoids pulling reviewers in before the branch is actually done. Only skip `--draft` if the user explicitly says the PR should be ready for review immediately.

## Steps

1. **Gather context before writing anything.** Run these together (they're independent):
   - `git status` — confirm there's nothing uncommitted that should be in the PR, and no untracked files that shouldn't be.
   - `git diff` — see staged/unstaged changes.
   - Check whether the branch tracks a remote and is up to date (`git status -sb` or `git rev-parse --abbrev-ref --symbolic-full-name @{u}` wrapped in a check), so you know whether a push is needed.
   - `git log main..HEAD` (or the actual base branch) and `git diff main...HEAD` — the **full** set of commits going into the PR, not just the latest one. A branch with several commits needs the PR body to reflect all of them, not just the tip.

2. **Run lint and tests before pushing.** CI fails on lint, so run the checks for every part of the repo the branch touches (`git diff --name-only main...HEAD`) and fix every reported issue, committing the fixes, before you push:
   - `server/` → `just server lint` (uses the pinned `go tool golangci-lint`; never a global install), `just server test`, `just server vet` and `just server vulncheck`.
   - `client/` → `just client lint` and `npm run check` in `client/`.
   - `server/proto/` → `just proto-lint`.
   Don't open the PR while any of these fail. If a tool itself crashes and you can't run it, say so in the PR body's test plan instead of claiming it passed.

3. **Check observability before pushing**, when the branch touches `server/` Go code. Read `git diff main...HEAD -- server` and go through the "Observability" checklist in `CLAUDE.md` for every new or changed code path: context loggers, spans, failures logged once at the right level, no secrets. Fix and commit what is missing. This isn't covered by lint or tests, so nothing else will catch it.

4. **Bring OpenSpec up to date before pushing.** Specs in `docs/openspec/` describe current behaviour, so a PR that changes behaviour must change them too (see "Update OpenSpec before every PR" in `CLAUDE.md`):
   - If the branch implements an OpenSpec change (`just spec list`), tick every task it completed in that change's `tasks.md`. When all tasks are done, archive the change with the `openspec-archive-change` skill (it syncs the delta specs into `docs/openspec/specs/`) and remove it from the Milestones section of `docs/openspec/README.md`. If tasks remain, leave the change open and say in the PR body which ones.
   - If the branch changes behaviour that no change covers, update the affected spec in `docs/openspec/specs/` directly.
   - Sweep for work left for later: unticked tasks, TODOs and "not yet" lines the branch adds (`git diff main...HEAD`), anything this session skipped or found but didn't fix, and every "follow-up" or "should" you were about to put in the PR body. Record each in an open change as "Deferred work" in `CLAUDE.md` describes. Before archiving, move what is unfinished to another open change.
   - Run `just spec validate` and commit the spec updates on the branch.
   In the PR body, link the change (`docs/openspec/changes/<name>/`, or its archive folder) the PR implements.

5. **Draft the title and body.** A human reviewer reads this before they read the diff — keep it short enough that they actually will. Favor a few tight bullets over an exhaustive rundown; skip anything the diff already makes obvious, and don't pad the body to look thorough.
   - Title: Conventional Commits format (`type(scope): short imperative summary`), under ~70 characters — same as this repo's commit messages (see `git log --oneline -20` for examples like `fix(auth): ...`, `chore(deps): ...`, `feat(scenes): ...`). Common types: `feat`, `fix`, `chore`, `docs`, `refactor`, `test`. Put detail in the body, not the title.
   - Body: use a HEREDOC so multi-line text and special characters survive the shell untouched — never try to inline a multi-line `-b` string.
   - Structure:
     ```
     ## Summary
     <1-3 bullet points on what changed and why>

     ## Observability
     <the logs and spans added, or why none are needed; leave out when no server code changed>

     ## Test plan
     - [ ] <specific, checkable steps a reviewer or CI would run>

     ## Follow-ups
     - <what is left>: tracked in `docs/openspec/changes/<change>/`
     ```
   - "Follow-ups" says `None` when nothing is left. Every item names the change whose files record it; don't mention later work elsewhere in the body.
   - If this session's context includes a PR attribution footer (Claude Code's own instructions specify this — check for a line like `🤖 Generated with [Claude Code](https://claude.com/claude-code)`), end the body with it. Don't invent a footer if none was specified.

6. **Push and create, in that order, only after confirming with the user if either is a new action:**
   - If the branch has no upstream yet or has unpushed commits, push it (`git push -u origin <branch>` or `git push`) — but only do this if the user has already asked you to open a PR; opening a PR implies pushing the branch that backs it, so a second confirmation isn't needed for the push itself.
   - Create the PR **as a draft**:
     ```bash
     gh pr create --draft --title "..." --body "$(cat <<'EOF'
     ## Summary
     - ...

     ## Test plan
     - [ ] ...

     ## Follow-ups
     None

     🤖 Generated with [Claude Code](https://claude.com/claude-code)
     EOF
     )"
     ```
   - If the user explicitly said the PR should be ready for review (not draft), omit `--draft`. Otherwise always include it — don't ask permission for this part, just do it; the draft rule is the whole point of this skill.

7. **Report back** with the PR URL (`gh pr create` prints it; also available via `gh pr view --json url`).

## What NOT to do without being asked

- Don't mark a draft PR as ready for review (`gh pr ready`) — that's a separate, explicit user request.
- Don't merge, enable auto-merge, or set auto-merge options.
- Don't force-push an existing PR's branch.
- Don't add reviewers, assignees, or labels unless asked — `auto-label-pr.yaml` already labels PRs automatically on open.
- Don't push to `main` or any protected branch directly.

If a `gh pr create` call fails because a PR already exists for the branch, don't create a duplicate — tell the user and offer to update the existing one (`gh pr edit`) instead.
