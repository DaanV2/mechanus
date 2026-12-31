# Event API

A WebSocket with JSON messages for software of your own: stream overlays, home automation, props. It tells what happens
in the game, can change the scene and can send messages to the GM.

## Connecting

```text
<ws|wss>://<host>[:<port>]/api/v1/events/{connectionId}
```

`connectionId` is one you make up, for the logs. Pass an API token in one of two ways:

| From | How |
| --- | --- |
| Anything that sets headers | `Authorization: Bearer <token>` |
| A browser | The subprotocols `mechanus.v1` and `mechanus.bearer.<token>` |

Any origin may connect. A cookie is never read, and a user or device token is refused (`401`).

```js
const socket = new WebSocket('ws://mechanus.local:8080/api/v1/events/overlay', [
  'mechanus.v1',
  `mechanus.bearer.${token}`
]);
socket.onmessage = (event) => console.log(JSON.parse(event.data));
```

## API tokens

An admin creates and revokes them under **API tokens** in the account menu. A token is shown once, always expires (at
most 2 years after it is created) and can't be changed: make a new one instead. Revoking it closes its connections.

| Scope | Allows |
| --- | --- |
| `scenes:events`, `campaigns:events`, `characters:events`, `journals:events`, `sessions:events`, `messages:events` | Receiving the events of that resource |
| `*:events` | Receiving every event |
| `scenes:execute` | Changing the scene being played |
| `messages:execute` | Sending messages to the GM |

## What the server sends

Every message is `{"type": "...", "data": {...}}`.

| Type | Data |
| --- | --- |
| `ready` | `scopes`. Sent first; everything that happens from here on is sent |
| `still-there` | Nothing. Sent every 30 seconds |
| `scenes.changed` | As the [MQTT scene event](../architecture/communication/mqtt.md#scene-events): `scene`, `variant`, `from` |
| `scenes.live` | `campaign`, `battleMapOnly`. Something of the scene changed: a token, fog, a hidden entity, ... |
| `campaigns.updated`, `campaigns.deleted`, `campaigns.members-changed` | `campaign` |
| `characters.token-changed` | `character` |
| `journals.changed`, `journals.notes-changed` | `campaign` |
| `sessions.switched` | `from`, `to`: campaign IDs, empty is none |
| `messages.received` | `sender` (name of the token), `text`, `sentAt` |
| `result` | `id` of the command, `deviceErrors` when a device could not be told |
| `error` | `id` of the command, `code`, `message` |

Events carry IDs, never content such as journal text. `scenes.live` can come many times a second while something moves on
the battle map. A client that falls 256 events behind is disconnected.

## What a client can send

A text message `{"type": "...", "id": "...", "data": {...}}`. `id` is optional and repeated in the answer. Commands are
done one at a time.

| Type | Scope | Data |
| --- | --- | --- |
| `scenes.activate` | `scenes:execute` | `scene`, optional `variant` |
| `scenes.set-variant` | `scenes:execute` | `variant`, empty for the default |
| `scenes.adjust` | `scenes:execute` | A light: `kind: "light"`, `target`, any of `on`, `brightness` (0 to 1), `color` (`#rrggbb`). Music: `kind: "music"`, `target`, any of `action` (`play`, `pause`), `volume` (0 to 1). A preset: `preset` |
| `scenes.clear-adjustment` | `scenes:execute` | `kind` (`light`, `music`, `custom`), `target` |
| `messages.send` | `messages:execute` | `text`, 1 to 500 characters |

```json
{ "type": "scenes.activate", "id": "1", "data": { "scene": "crypt", "variant": "night" } }
```

`code` is one of `invalid`, `forbidden` (the token misses the scope), `not_found`, `failed_precondition` (no scene or
campaign is being played) and `internal`.

Messages show on the game master page as a popup and in a list of the last 50, which is empty after a restart of the
server. They are also written to the server log.

## Closing

| Status | Meaning |
| --- | --- |
| `1001` | The server stops |
| `1008` | The token was revoked or expired |
| `1013` | The client read too slowly |
