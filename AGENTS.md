# Instructions for AI agents

Read [`CLAUDE.md`](./CLAUDE.md) before doing any work in this repository. It applies to every AI agent, not only Claude: project overview, layer boundaries, commands, conventions, git workflow, and the checks that must pass before a commit or pull request.

Change those rules in `CLAUDE.md`, not here, so there is one copy to keep up to date.

## Skills

Skills are Markdown instructions for one kind of task. Follow the matching one, reading the file yourself if your tool doesn't load it.

| Task | Skill |
| --- | --- |
| Opening a pull request (always as a draft unless the user says otherwise) | [`.claude/skills/pr-creation`](./.claude/skills/pr-creation/SKILL.md) |
| Proposing, exploring, applying, updating, syncing or archiving an OpenSpec change | `openspec-*` in [`.agents/skills`](./.agents/skills/) (also in `.claude/skills`) |

The `openspec-*` skills are generated: regenerate them with `just spec skills` instead of editing them. See [`docs/openspec/README.md`](./docs/openspec/README.md).
