# Design

## Context

| Who | Hears about changes today |
| --- | --- |
| Screens | Pushed over the WebSocket: the full state on connect, then updates |
| GM page | The answer to its own actions. Device statuses every 10 seconds |
| Journal page | Every 10 seconds |
| Devices page | Every 5 seconds |
| MQTT | Scene and variant changes (`OnSceneChange`), once the devices are done |

What is there already: `events.Hooks`, the `OnChange` of journals, `OnUpdate` / `OnDelete` of campaigns, a connect stream in use (`DeviceService.Pair`), and closing a connection with its session (`watchSession` of the WebSocket handler).

What gets in the way:

- `SceneService` has no single sign that the scene changed. A nil `pending` means "no device to tell", which is also the answer after moving a hidden entity, or switching to a campaign without a scene
- Adding or removing a member of a campaign calls no hook
- Neither does a note in a journal, the journal page only shows those of others by reading every 10 seconds
- `DeviceMonitor` works out a status when it is asked. Nothing notices a broker or light that drops out
- `SceneServiceHandler.active` takes 7 locks and reads the map file under one of them. Pages will ask for it more often

## Goals / Non-Goals

**Goals:**

- A page that is open shows what others changed within a second or so, a device that drops out within about 10 seconds
- No second place that decides who may see what

**Non-Goals:**

- Replacing the screen WebSocket. Screens keep getting the data itself, a drag has to be smooth there
- An event bus, event sourcing, or keeping signals for later
- Lists that only change while somebody edits them on another page: scenes, characters, users. Those are read when the page opens

## Decisions

### Signal, then read again

The stream says "the scene changed" or "the journal of this campaign changed", never what it changed into. The page reads it with the existing call, which does its own checks. A missed or double signal does no harm, as the page always reads the current state.

Alternatives: polling more often stays behind and costs reads when nothing happens. Pushing the data itself is faster, but every rule on who may see what (hidden entries, private notes) is then needed a second time.

### One event per live change

`SceneService.OnLiveChange` is an `events.Hooks` hook, called with the ID of the campaign being played, and whether only something on the battle map moved: a token, a camera or fog. The GM page shows none of those, so the scene topic skips them; saving the state during play needs them. It is called after the change is in memory and the lock is released, and before waiting for devices: a slow light must not hold up a page. The context doesn't end with the request.

It is raised in the shared code of `pending.go`, not by each method. That needs the result of `untangle-server-flow` to say whether the scene changed, also when there is no device to tell. A refused change, a ping, a ruler, and a refresh that changes nothing on a device raise nothing.

Restoring the active scene on startup raises one too, a page can be open by then. Leaving it on shutdown doesn't.

`OnSceneChange` stays as it is for MQTT: it comes after the devices are done, in the order of the transitions, with the transition.

### One stream per visible page

`updates/v1`, `UpdateService.Subscribe` takes the topics of the page and answers with a stream:

| Topic | Raised by | May subscribe, same as the call it is read with |
| --- | --- | --- |
| scene | `SceneService.OnLiveChange` | GM (`SceneService.GetActive`) |
| journal of a campaign | `journals.OnChange` and `OnNotesChange`, campaign deleted, members changed | Members and GMs (`JournalService.List`) |
| device statuses | `DeviceMonitor` | GM (`SceneService.ListDeviceStatuses`) |
| devices | `DeviceService`, the screen connections | Admin (`DeviceService.List`) |

A topic the caller may not read refuses the whole stream. The checks are in `Subscribe` itself, as for every handler.

Browsers allow about 6 connections to a server over plain HTTP/1.1, which is how the client is served on a home network. A stream holds one, so a handful of open tabs would block every other call. So a page has one stream for all its topics, closes it while the tab is hidden, and opens it again when the tab is shown.

Alternative: a second WebSocket, which has a much higher limit. It would need its own messages, authentication and reconnecting, next to what connect gives for free.

### The page reads after the stream is open

The first message confirms the subscription, and the page reads its data on it. The same goes for every reconnect. So nothing gets lost between the first read and the subscription, or while the connection was gone, and the server doesn't have to remember signals.

A page drops an answer that was overtaken by a later one, as the journal page already does, and never overwrites what somebody is typing. That includes the answers to its own actions: a slow read that started before a variant switch must not put the old variant back.

### Slow pages and quick changes

`application/services/updates` keeps the set of changed topics per subscriber, and wakes its stream. Adding to a set never blocks, so a hook never waits for a page. The first signal goes out at once, the next ones at most twice a second, and the last change always gets one. A drag never reaches a page, as said above, and a page that shows positions later on gets a few reads out of it.

The service holds topics only, no data of other services.

### When a stream ends

- **With the session**: when the token expires or the session is revoked, like the screen WebSocket. They share that code and the `session-check-interval` setting. The page refreshes its token and subscribes again
- **On losing access**: when a member is removed from a campaign, or the campaign is deleted, the server ends every stream that follows its journal. The pages subscribe again, and the check in `Subscribe` decides who still may, so that rule stays in one place. A page that is refused reads once more, which clears it as it does now, and doesn't try again
- **On shutdown**: the service ends its streams in `BeforeShutdown`, otherwise the server waits for them
- **Without a word**: the server sends an empty message every 30 seconds. A page that hears nothing for longer reconnects, for example after a laptop slept

Taking a member off a campaign needs a hook, `campaigns.OnMembersChange`.

### Dropped devices

`DeviceMonitor` compares the statuses with the last ones and signals when they differ. It does so:

- when a screen connects or disconnects, once the connection is off the list
- when an instruction succeeds or fails
- every 10 seconds, only while somebody is subscribed, for what only shows when asked: brokers, lights, an edited room file

That is one check for all pages, instead of one per page. The time of the last instruction alone is not a difference.

The hook for connections belongs to the screen connections, which are in `engine` until `move-screens-out-of-engine` is done. Adding it before that gives `engine` another import of `infrastructure`, so these tasks wait for it.

### Observability

- One trace per signal sent, `updates.Signal`, linked to the stream and with the topics: a trace of the stream itself would grow for as long as it lasts, like `authentication.CheckSession`, the periodic check of a session
- A metric for the open streams, `mechanus.update.streams`, next to the one for screen connections
- Opening and ending a stream is logged at `Debug`, a session that ended it at `Info`, a refused topic as every other refused call
- No secrets are involved: signals hold topics and campaign IDs

## Risks / Trade-offs

- [Every signal costs a read by each open GM page] → not for play on the battle map, at most twice a second, from one snapshot that doesn't read files under the lock (task group 3 of `untangle-server-flow`)
- [A private note that changes signals the journal to everyone who reads it] → notes have a hook of their own, so the info boards aren't composed again for them. Telling who may see a note would be a second place for that rule
- [A hidden entry that changes still signals the journal to players] → they learn that something changed, not what. The same shows from the order in which entries appear
- [Several visible windows on one computer] → each takes a connection, up to about 5 is fine

## Open Questions

None.
