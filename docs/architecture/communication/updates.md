# Updates for open pages

A page that is open shows what others change without a reload. The server only says **what** changed, and the page reads it again with the call it already uses. That call does its own access checks, so who may see what is decided in one place, and a signal that is missed or sent twice does no harm.

Pages have a WebSocket path of their own for this, `/api/v1/pages/{connectionId}`. Screens have [another](./websocket.md), over which they get their state itself.

```ascii
 GM hides an entity            server                               page of another GM
        │                        │ ◄────── Follow(scene) ──────────────── │
        │                        │ ─────── Following ───────────────────► │
        │                        │ ◄────── SceneService.GetActive ─────── │
        │ ── SetEntityHidden ──► │                                        │
        │                        │ AfterLiveChange ─► updates.Service     │
        │                        │ ─────── Changed(scene) ──────────────► │
        │                        │ ◄────── SceneService.GetActive ─────── │
```

## The connection

Only signed-in users can connect, with the same [credentials](./websocket.md#browser-credentials) as for a screen. Every frame is one binary message of `shared/proto/pages/v1`. The connection ID is one the page makes up, for the logs.

The page sends `Follow` with 1 to 16 topics, which replace what it followed before. One topic it may not read refuses them all.

| Topic | Signalled when | Who may follow it |
| --- | --- | --- |
| `scene` | anything of the scene being played changed, or the campaign being played. Not for what only moves on the battle map: tokens, cameras and fog, which no page shows | GMs |
| `journal` of a campaign | an entry or a note changed | Members of the campaign and GMs |
| `messages` | an external client sent a message over the [event API](../../api/events.md) | GMs |

| Message of the server | Meaning |
| --- | --- |
| `Following` | Everything that changes from here on is told: read it all. Comes again when who may read a topic changed, and this user still may |
| `Changed` | These topics changed, read them again |
| `Refused` | The user may not read one of the topics, or not anymore. The page follows nothing now |
| `StillThere` | Nothing changed for 30 seconds |

Quick changes are bundled: the first is told at once, the next ones at most twice a second, and the last one always. A change never waits for a page.

The server closes the connection with status 1008 when the token expires or the session is revoked ([authentication](../authentication.md#jti-session-revocation)), and 1001 when it stops.

## In a page

```ts
const unfollow = follow([
  { topic: 'journal', campaignId, read: load },
  { topic: 'scene', read: loadBoard }
]);
onDestroy(unfollow);
```

`follow` (`client/src/lib/updates/follow.ts`) takes care of the rest:

- It reads everything on `Following`, also after a reconnect, as nothing was told in between.
- It reads one topic once at a time, and again afterwards when it changed meanwhile.
- It is only connected while the tab is visible: every signal costs a read. Use **one** `follow` per page, with all its topics.
- It connects again after a lost connection, or 45 seconds of silence.
- It asks for a new token when the connection was closed with status 1008 or couldn't be opened, as a browser can't see why. The server refusing that one means the session is over, anything else is tried again.
- When the page is refused or the session is over, it reads once more, so the page can take away what the user may no longer see, and stops.

The page itself handles the errors of its reads, never overwrites what somebody is typing, and doesn't let a slow read undo the answer of an action that was started after it (`run` in the GM page).

## Adding a topic

1. Add a message to the `Topic` oneof in `topics.proto`, and run `just proto`.
2. Add it to `application/services/updates`, with a method that an event can call, and register it with the event bus in `components.ConnectEvents`.
3. Convert it in `infrastructure/transport/websocket/topics.go`, and check who may follow it in `page.checkTopic`: the same as the call it is read with.
4. Add it to `Followed` in `follow.ts`.
