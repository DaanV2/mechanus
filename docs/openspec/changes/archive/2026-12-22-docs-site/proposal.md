# Proposal

## Why

Milestone M6 (Polish & release). Someone else must be able to install Mechanus on a home network, and today the docs only live as Markdown in the repo, ordered by topic with no split between "install it", "configure it" and "understand or change it". There is no way to build a `config.yaml` without reading the flags in the Go code. A published docs site fixes both, and a config builder on it makes the settings discoverable.

## What Changes

- A docs site built with SvelteKit (`adapter-static`), rendering the Markdown in `docs/`, published to GitHub Pages by a new workflow on pushes to `main`. PRs build the site without deploying, to catch broken links.
- Docs reordered by audience and kind: Get started, Guides, Tools, Reference, Concepts, Developer. Files that mix kinds are split, links and cross-references are fixed, and old paths keep working through redirects.
- `mechanus config schema` prints a JSON Schema of `config.yaml` (key, type, default, description, plus flag and environment variable names), generated from the Go config sets.
- That schema is published at a stable URL (`<site>/schema.json`) so users can reference it from their own config file for editor validation and completion (`# yaml-language-server: $schema=...`, or `"$schema"` in JSON).
- A config builder page: a form generated from that schema, with live YAML preview, copy and download, and the config file locations per OS.
- A settings reference page generated from the same schema.
- `docs/openspec/` is not published; the site links to it on GitHub.
- `server/docs` and `client/docs` stay as they are and are neither published nor moved; the site only has to build and deploy automatically. Migrating them is recorded in [`add-user-documentation`](../add-user-documentation/).
- Complements [`add-user-documentation`](../add-user-documentation/), which writes the missing guides; this change gives them a home and structure.

## Capabilities

### New Capabilities

- `docs-site`: the published documentation site and how it is built and deployed
- `config-schema`: the machine-readable description of server settings and the builder that uses it

### Modified Capabilities

None.

## Impact

- New `docs/site/` SvelteKit project (own `package.json`), new `.github/workflows/pages.yaml`
- `docs/` Markdown split where a page mixed kinds (files are otherwise not moved); `README.md` files and in-repo links to moved pages updated (`server/docs` and `client/docs` pages themselves are untouched)
- `server/cmd/config/` gets a `schema` command; `server/infrastructure/config` gets metadata (descriptions) for each setting
- Repo Pages settings: source set to GitHub Actions (manual, by a maintainer)
