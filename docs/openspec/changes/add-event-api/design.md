# Design

## Context

MQTT already publishes scene events (see `device-drivers`). The event API mirrors that schema.

## Decisions

- JSON WebSocket only
- Same event schema as MQTT
- API tokens are JWT + JTI, created and revoked by admins

## Open Questions

- Do clients also hear about live changes (a moved token, fog), or only about scenes and variants as MQTT does? `Scenes.AfterLiveChange` of the event bus could feed it, but only says that something changed, and what a token does may not be for everyone
- Exact scopes. Candidates: `events:read` (subscribe), `events:write` (custom events in the GM view), `scenes:control` (activate / switch variant / adjust) — roadmap TBD
