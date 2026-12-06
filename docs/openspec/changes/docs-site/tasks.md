# Tasks

## 1. Site scaffold and Pages workflow

- [ ] 1.1 Create `docs/site/` (SvelteKit, `adapter-static`, mdsvex, Tailwind, eslint, prettier) with layout, sidebar from `nav.ts`, heading anchors, edit-on-GitHub link and dark mode
- [ ] 1.2 Load the Markdown in `docs/` (excluding `openspec/` and `site/`), rewrite repo-relative links to routes and fail the build on unresolved links
- [ ] 1.3 Add Pagefind search to the build
- [ ] 1.4 Add `.github/workflows/pages.yaml` (build on PR, build and deploy on `main`, path filters) and note the required repo setting "Pages source: GitHub Actions"
- [ ] 1.5 Tests: Playwright smoke test of the built site (home, a page, search, a 404) and a unit test of the link rewriting
- [ ] 1.6 Docs: `docs/development.md` section on running and building the site; run `just client lint`-equivalent checks for `docs/site`

## 2. Reorganise the docs

- [ ] 2.1 Move pages into Get started, Guides, Reference, Concepts and Developer, splitting mixed pages (`configuration/database.md`, `architecture/scenes.md`) by kind
- [ ] 2.2 Add redirect stubs for every moved page and fix links to moved pages in all `README.md` files, `CLAUDE.md`, `server/docs` and `client/docs` (links only; their content stays)
- [ ] 2.3 Tests: CI link check passes; a test that every old path has a redirect
- [ ] 2.4 Docs: new `docs/README.md` index matching the sections, linking `server/docs` and `client/docs` on GitHub

## 3. Config schema and builder

- [ ] 3.1 Add `mechanus config schema` in `server/cmd/config/`, walking the registered config sets and printing a JSON Schema (2020-12) with `default`, `description`, `x-mechanus-flag` and `x-mechanus-env`, redacting secret defaults, marking computed defaults, and allowing an optional `$schema` property
- [ ] 3.2 Add missing descriptions to every flag and a Ginkgo test that fails on an undescribed flag, on a key in `docs/examples/config.yaml` that the schema lacks, on `docs/examples/config.yaml` not validating against the schema, and on a config file with a `$schema` key failing to load
- [ ] 3.3 Logs and traces: none beyond the existing `cmd/` logging; confirm against the Observability checklist and say so in the PR body
- [ ] 3.4 Pages workflow builds the server, generates the schema, passes it to the site build and publishes it as `schema.json` at the site root
- [ ] 3.5 Build the config builder page: schema-driven form, YAML serializer omitting defaults, preview with the `yaml-language-server` `$schema` modeline, copy, download, config locations per OS
- [ ] 3.6 Tests: unit test of the YAML serializer; Playwright test that changing a setting updates the preview, the download is valid YAML, and the built site serves `schema.json` as valid JSON
- [ ] 3.7 Docs: guide page for the builder and one on referencing `schema.json` from `config.yaml` (VS Code, JetBrains, Neovim); add the modeline to `docs/examples/config.yaml`

## 4. Generated settings reference

- [ ] 4.1 Generate the Reference settings page from the schema, grouped by config set, with flag, env var and default
- [ ] 4.2 Link the generated page from `server/docs` settings text it overlaps with (that file isn't migrated or removed here)
- [ ] 4.3 Tests: build fails if the generated page is empty or lacks a known setting

## Workflow follow-up

- Run the lint checks from CLAUDE.md for every part touched (`just server lint`, `just server test`, `just server vet`, `just server vulncheck`, site lint and `just spec validate`)
- Add the change to M6 in `docs/openspec/README.md`
- Record anything deferred in an open change (CLAUDE.md, Deferred work), then archive and update the milestone list
