# Design

## Context

The docs site publishes `docs/` to GitHub Pages and serves the settings schema at `schema.json` (spec `docs-site` and `config-schema`).

## Open Questions

- Custom domain, or the default `/<repo>/` base path? Only changes a config value, but settle it before the schema URL is announced: users put it in their config files, and Pages can't redirect a JSON file.
- Versioned docs and per-release schemas (`schema/v1.2.0.json`), or latest only? Latest only today.
