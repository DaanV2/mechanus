# Design

## Context

- `docs/` holds ~25 Markdown pages ordered by topic (`architecture/`, `configuration/`, `getting-started/`, `api/`), plus `examples/` and `openspec/`. Pages link to each other and to `../server/docs` and `../client/docs` with repo-relative paths.
- Config is Viper config sets in `server/infrastructure/config`, registered as flags in `server/cmd/*.go`. `docs/examples/config.yaml` is the only sample.
- The client is a SvelteKit SPA with `adapter-static`, Tailwind and eslint set up. `server/cmd/config/` already has a `paths` command.
- No Pages workflow exists. Existing CI is split per area (`*-checks.yaml`).
- See proposal.md for motivation.

## Goals / Non-Goals

**Goals:**
- One toolchain (Svelte) shared with the client, so the builder is a normal Svelte component.
- The Markdown in `docs/` stays the source of truth and stays readable on GitHub.
- Settings docs and builder cannot drift from the code.

**Non-Goals:**
- Versioned docs per release (see Open Questions).
- Publishing `docs/openspec/`.
- Rewriting the guides themselves (`add-user-documentation`).
- Sharing code with the app client beyond lint and Tailwind config.
- Migrating `server/docs` and `client/docs`; they stay where they are, and the site links to them on GitHub.

## Decisions

**SvelteKit, in `docs/site/`.** `adapter-static` with prerendering and a base path from config. Chosen over Astro Starlight: one framework for the repo and a Svelte builder with no island glue, at the price of building the docs chrome (sidebar, layout, anchors, edit link) ourselves. Kept small by deriving the sidebar and the home page from a single `src/lib/nav.js`.

**Markdown stays in `docs/`, the site reads it.** A Vite plugin globs `../**/*.md` (excluding `openspec/`, `site/`) and renders each file to HTML with remark and rehype (GFM, Shiki, heading anchors); the layout shows it with `{@html}`. mdsvex (Markdown as a Svelte component) was tried first and dropped: it parses `<uuid>`, `<ws|wss>://` and `{screenId}` in the existing pages as Svelte syntax and fails to compile them, and the pages must stay valid GitHub Markdown. Page order and section come from `nav.js`, not file names, so sorting the pages into sections moves no files: only mixed pages are split. Repo-relative links are rewritten to site routes at build time; a link that resolves to nothing fails the build.

**Sections: Get started, Guides, Tools, Reference, Concepts, Developer.** Pages can nest one level in the sidebar (Install holds Docker and Run the app directly; Set up a screen holds Keep screens awake) while routes stay flat. Tools holds interactive pages such as the config builder. `getting-started/*` → Get started; the how-to parts of `configuration/*` → Guides; `config-file.md` and generated settings → Reference; `scenes.md` and `mdns.md` → Concepts; remaining `architecture/*`, `api/*`, `development.md`, `contributing.md` → Developer. Mixed pages (`configuration/database.md`, `architecture/scenes.md`) are split by kind.

**Redirects.** Pages has no server-side redirects, so a page's previous path (its file path in `docs/`, such as `configuration/battle-maps`) is a prerendered "this page has moved" page with a canonical link and a `<meta http-equiv="refresh">`. They are derived from `nav.js`: the `source` of every item, plus its `formerly` list for a slug or section the site published before. A unit test holds the old paths as a hand-written list. SvelteKit's own prerendered redirect was tried and dropped: it writes a bare `<script>` without `<html>`.

**Search with Pagefind** run on the build output; it needs no server.

**Schema generated from the Go config sets.** `mechanus config schema` walks the registered flags (name, type, default, usage) and emits a JSON Schema (draft 2020-12) of `config.yaml`: nested objects follow the key hierarchy (`server.static.folder`), and each property carries `type`, `default`, `description` and the extensions `x-mechanus-flag` and `x-mechanus-env`. Descriptions come from the flag usage strings, so the "every setting is described" check is a test over the same walk. Env var names come from the Viper prefix and key replacer rather than a hand-kept list. The site build and the builder consume this one file, so there is no second format.

**Published as `<site>/schema.json`.** The Pages workflow builds the server, runs the command and copies the output to `static/schema.json` (git-ignored in the repo, present in the deployed site) next to the site build, so it is served from a stable URL. `$id` is that URL. The schema allows an optional top-level `$schema` property, so a config file that references it still loads. Users reference it with a modeline comment in `config.yaml` (`# yaml-language-server: $schema=https://<owner>.github.io/mechanus/schema.json`), which the YAML language server in VS Code, JetBrains and Neovim understands; the guide page and the builder output include that line. Latest only: it always describes `main`, and `additionalProperties` is not set to `false`, so a user on an older release isn't flagged for keys their version still accepts.

**Builder is client-side only.** Form state to YAML with a small serializer that omits defaults; no data leaves the browser. Which settings are shown is driven by the schema, with optional grouping hints in `nav.ts`-style metadata rather than in the Go code.

**Workflow.** `.github/workflows/pages.yaml`: on PR and `main`, set up Go and Node, generate the schema, build the site, check links; deploy only on `main` via `actions/upload-pages-artifact` + `actions/deploy-pages`. Path filters cover `docs/**` (except `docs/openspec/`) and `server/infrastructure/config/**`, `server/cmd/**`.

**Observability.** `config schema` is a one-shot CLI command like `config paths`: it uses the package `log` as `cmd/` is allowed to, and adds no spans, metrics or changes-made logs. No secrets are involved: defaults are printed, so a setting whose default is a secret must be redacted in the schema.

## Risks / Trade-offs

- [We own the docs UI forever] → keep it to a layout, a sidebar from `nav.ts`, Pagefind and prose styling; no custom theming system.
- [Reorganising breaks links in issues, READMEs and old releases] → redirect stubs, a link check in CI, and `README.md` files updated in the same PR.
- [Schema drifts from Viper behaviour (e.g. config-file-only keys without flags)] → derive from the registered config sets and add a test that every key in `docs/examples/config.yaml` exists in the schema.
- [Defaults that depend on the machine (paths, hostnames)] → the schema marks them as computed with a description instead of a literal value.
- [Pages deploy needs the repo setting changed by a maintainer] → called out in tasks and the PR body.
- [The schema URL ends up in users' files, so moving the site (e.g. to a custom domain) breaks editor validation there, and Pages can't redirect a JSON file] → the schema failing to load only loses completion, never breaks Mechanus; decide on a custom domain before announcing the URL.
- [`main`'s schema flags or lacks keys for users on other releases] → no `additionalProperties: false`; per-release schemas are an Open Question.

## Migration Plan

1. Land the site scaffold publishing the docs as they are.
2. Reorganise in a second PR, with redirects.
3. Add the schema command, then the builder and generated reference.
Rollback is removing the workflow; the Markdown in `docs/` is unchanged by the site itself.

## Open Questions

- Custom domain, or the default `/<repo>/` base path? Only changes a config value, but settle it before the schema URL is announced (see Risks).
- Versioned docs and per-release schemas (`schema/v1.2.0.json`), or latest only? Start with latest only.
