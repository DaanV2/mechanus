# Updates for open pages

A page that is open shows what others change without a reload. The server only says **what** changed, and the page reads it again with the call it already uses. That call does its own access checks, so who may see what is decided in one place, and a signal that is missed or sent twice does no harm.

Screens don't use this: they get their state itself over the [WebSocket](./websocket.md).

```ascii
 GM hides an entity            server                               page of another GM
        │                        │ ◄────── Subscribe(scene) ───────────── │
        │                        │ ─────── {} confirmed ────────────────► │
        │                        │ ◄────── SceneService.GetActive ─────── │
        │ ── SetEntityHidden ──► │                                        │
        │                        │ OnLiveChange ─► updates.Service        │
        │                        │ ─────── {changed: scene} ────────────► │
        │                        │ ◄────── SceneService.GetActive ─────── │
```

## The stream

`UpdateService.Subscribe` (`shared/proto/updates/v1`) takes 1 to 16 topics and answers with a stream. One topic the caller may not read refuses all of it.

| Topic | Signalled when | Who may follow it |
| --- | --- | --- |
| `scene` | anything of the scene being played changed, or the campaign being played. Not for what only moves on the battle map: tokens, cameras and fog, which no page shows | GMs |
| `journal` of a campaign | an entry or a note changed | Members of the campaign and GMs |

| Message | Meaning |
| --- | --- |
| The first, empty | The subscription is active, everything that changes from here on is told |
| With topics | These changed, read them again |
| Empty, every 30 seconds | The connection is still there |

Quick changes are bundled: the first is told at once, the next ones at most twice a second, and the last one always. A change never waits for a page.

The stream ends when the token expires or the session is revoked ([authentication](../authentication.md#jti-session-revocation)), when somebody was removed from the campaign or it was deleted, and when the server stops. The page subscribes again, and is refused if it may no longer read the topic.

## In a page

```ts
const unfollow = follow([
  { topic: 'journal', campaignId, read: load },
  { topic: 'scene', read: loadBoard }
]);
onDestroy(unfollow);
```

`follow` (`client/src/lib/updates/follow.ts`) takes care of the rest:

- It reads everything when the stream is confirmed, also after a reconnect, as nothing was told in between.
- It reads one topic once at a time, and again afterwards when it changed meanwhile.
- It only has a stream while the tab is visible. Browsers allow about 6 connections to a server over HTTP/1.1, and a stream holds one: use **one** `follow` per page, with all its topics.
- It connects again after a lost connection, or 45 seconds of silence. When the server refuses, it reads once more, so the page can take away what the user may no longer see, and stops.

The page itself handles the errors of its reads, never overwrites what somebody is typing, and doesn't let a slow read undo the answer of an action that was started after it (`run` in the GM page).

## Adding a topic

1. Add a message to the `Topic` oneof in `updates.proto`, and run `just proto`.
2. Add it to `application/services/updates`, with a method that a hook can call, and register that hook in `components.BuildServer`.
3. Check who may follow it in `UpdateServiceHandler.Subscribe`: the same as the call it is read with.
4. Add it to `Followed` in `follow.ts`.
