# Design

## Context

Secret storage exists after `add-secret-storage`. Settings are read through the `integrations.*` config sets.

## Decisions

- Lookup order: flag, environment variable, `config.yaml`, then the stored secret
- A stored value is write only

## Open Questions

- Who may set secrets: every GM, or admins only?
- Which secrets get a field: MQTT password, Home Assistant token, Hue app key, Spotify client ID?
- Does a new value apply at once, or after a restart?
