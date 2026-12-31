# Design

## Context

MQTT already publishes scene events (see `device-drivers`). The event API mirrors that schema, and is fed by the
event bus (`application/events`).

## Decisions

- JSON WebSocket only, on `/api/v1/events/{connectionId}`
- Every event of the event bus is sent, not only scene changes. A scene change carries the same data as the MQTT scene
  event; the others carry IDs only, never content
- Clients can change the scene (activate, variant, adjust, clear an adjustment, not switch campaigns) and send a text
  message to the GM
- Scopes are `<resource>:<action>`: `events` is receiving, `execute` is doing. `scenes|campaigns|characters|journals|sessions|messages:events`,
  `*:events` for all of them, `scenes:execute` and `messages:execute`
- API tokens are JWT + JTI, created and revoked by admins, shown once. They always expire, at most 2 years after
  creation. The scopes are stored with the token in the database, not in the JWT
- Signing keys are kept long enough to verify a 2 year token, and the JTI cleanup leaves JTIs alone until they expire
- The endpoint takes the token from the `Authorization` header or the bearer subprotocol, never from a cookie, so any
  origin may connect (stream overlays are served from elsewhere)
- Messages show on the game master page as a popup and in a feed. The feed is in memory, empty after a restart. Each
  message is written to the server log with sender, campaign and text. A campaign audit log is `add-campaign-audit-log`
- A client that reads too slowly is disconnected instead of holding up the game

## Open Questions

None.
