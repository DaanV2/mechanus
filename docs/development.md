# Development

## Getting started

Install tools:

- [Go](https://go.dev/)
- [Docker](https://www.docker.com/)
- [Nodejs](https://nodejs.org/en)
- [just](https://github.com/casey/just) — runs the recipes in the `.justfile`s (`just --list`)
- [OpenSpec](https://github.com/Fission-AI/OpenSpec) — specs and planned changes in [docs/openspec](./openspec/README.md):
  `npm install -g @fission-ai/openspec@2.1.0` (keep in step with `OPENSPEC_VERSION` in
  `.github/workflows/openspec-checks.yaml`), then `just spec list`

if you working on frontend check [client/docs/development](../client/docs/development.md).  
if you working on backend check [server/docs/development](../server/docs/development.md).

## Docker Compose for Local Development

For local development, you can use Docker Compose with the watch feature to automatically rebuild the application when code changes are detected.

### Start with Watch Mode

To start the application with automatic rebuilds on code changes:

```bash
docker compose watch # OR just dev
```

This will:

- Build and start the mechanus container
- Watch for changes in:
  - Server Go files (`./server`)
  - Client source files (`./client/src`)
  - Client configuration files (package.json, vite.config.ts, etc.)
  - Shared proto files (`./shared`)
- Automatically rebuild the container when relevant files change

### Regular Start (without watch)

To start without watch mode:

```bash
docker compose up
```

### Stop and Clean Up

```bash
docker compose down # OR just dev-stop
```

### Ports

The following ports are exposed:

- `8080` - Main web server (HTTP). Configurable via `--server.port` / `SERVER_PORT`.
- `8443` - Reserved in `docker-compose.yaml` for a future HTTPS listener; the server does not yet bind to it.

## CI

| Workflow | Runs on | What |
| --- | --- | --- |
| [`pr.yaml`](../.github/workflows/pr.yaml) | pull requests, drafts too | the checks for what changed; `✅ PR gate` is the one required check |
| [`main.yaml`](../.github/workflows/main.yaml) | push to `main` | a reduced set: proto, Linux build and test, Docker build |
| [`nightly.yaml`](../.github/workflows/nightly.yaml) | every night, or by hand | everything; a failure opens an issue. Run it before publishing a release |

The jobs are reusable workflows in [`.github/workflows/`](../.github/workflows/), their shared steps composite actions in [`.github/actions/`](../.github/actions/).
Which paths run which checks is in [`.github/scripts/changes.sh`](../.github/scripts/changes.sh); a path it does not know runs everything.
Test the scripts with `bash .github/scripts/test.sh` (needs `jq`).

## Docs generated from Go comments

Some Markdown sections are written as Go comments, next to the code they describe, and copied into the docs by
[go-document-it](https://github.com/DaanV2/go-document-it) (pinned in `server/go.mod`). Such a section starts with an HTML
comment naming its source. Edit the Go comment, not the section, then run:

```bash
just server documentation         # also rewrites server/docs/settings.md
just server documentation-check   # fails when a section is stale, as CI does
```

To generate a section, end a Go doc comment with a directive naming the file (from the repository root) and the heading,
which must already be in the file:

```go
//documentit:markdown docs/architecture/scenes.md "### Effective instructions"
```

The whole section is replaced, sub headings included, so point a directive at a section without any. The comment is
copied as is: put placeholders such as `<scene id>` in backticks, and Go doc links such as `[Config]` stay literal.

## Docs site

The documentation is published to GitHub Pages by [`.github/workflows/pages.yaml`](../.github/workflows/pages.yaml) on every push to `main`. The site is a SvelteKit project in [`docs/site/`](./site/) that renders the Markdown in `docs/` (not `docs/openspec/`); pull requests that change it build it (through `pr.yaml`) without deploying.

```bash
cd docs/site
npm ci
npm run dev          # http://localhost:5173, generates the config schema first (needs Go)
npm run build        # what CI runs: renders every page, builds the search index, checks the output
npm run test         # unit tests
npm run test:e2e     # browser tests against the build (npm run preview serves build/ like Pages); set PLAYWRIGHT_BROWSER_PATH to use an installed browser
npm run schema       # regenerate static/schema.json with `mechanus config schema`
```

- Which page is where is decided in [`docs/site/src/lib/nav.js`](./site/src/lib/nav.js): a Markdown file that is linked to but missing there fails the build, as does a link to nothing. When a page's slug or section changes, add its old address to the item's `formerly` list and to `docs/site/tests/unit/redirects.test.ts`, so links to it keep working. Links to files outside the site (`docs/openspec`, `server/docs`, examples) become GitHub links.
- Pages are rendered with a Vite plugin (remark + rehype) instead of as Svelte components, so text such as `<uuid>` or `{screenId}` in a page is just text.
- The site is served from `/<repo>/` on GitHub Pages. A maintainer must set **Settings › Pages › Source** to **GitHub Actions** once.
- `schema.json` at the site root is the output of `mechanus config schema` for the commit that was deployed.
