# Design

## Context

| Who | Hears about changes today |
| --- | --- |
| Screens | Pushed over the WebSocket: the full state on connect, then updates |
| GM page | The answer to its own actions. Device statuses every 10 seconds |
| Journal page | Every 10 seconds |
| Devices page | Every 5 seconds |
| MQTT | Scene and variant changes (`Scenes.AfterSceneChange`), once the devices are done |

What is there already: `events.Hooks`, the events of journals and campaigns, the screen WebSocket with its authentication, and closing a connection with its session (`watchSession` of the WebSocket handler).

What gets in the way:

- `SceneService` has no single sign that the scene changed. A nil `pending` means "no device to tell", which is also the answer after moving a hidden entity, or switching to a campaign without a scene
- Adding or removing a member of a campaign calls no hook
- Neither does a note in a journal, the journal page only shows those of others by reading every 10 seconds
- `devices.Monitor` works out a status when it is asked. Nothing notices a broker or light that drops out
- `SceneServiceHandler.active` takes 7 locks and reads the map file under one of them. Pages will ask for it more often

## Goals / Non-Goals

**Goals:**

- A page that is open shows what others changed within a second or so, a device that drops out within about 10 seconds
- No second place that decides who may see what

**Non-Goals:**

- Replacing the screen WebSocket. Screens keep getting the data itself, a drag has to be smooth there
- A message queue, event sourcing, or keeping signals for later. The event bus of `untangle-server-flow` only groups the hooks
- Lists that only change while somebody edits them on another page: scenes, characters, users. Those are read when the page opens

## Decisions

### Signal, then read again

The server says "the scene changed" or "the journal of this campaign changed", never what it changed into. The page reads it with the existing call, which does its own checks. A missed or double signal does no harm, as the page always reads the current state.

Alternatives: polling more often stays behind and costs reads when nothing happens. Pushing the data itself is faster, but every rule on who may see what (hidden entries, private notes) is then needed a second time.

### One event per live change

`Scenes.AfterLiveChange` is an event of the event bus, called with the ID of the campaign being played, and whether only something on the battle map moved: a token, a camera or fog. The GM page shows none of those, so the scene topic skips them; saving the state during play needs them. It is called after the change is in memory and the lock is released, and before waiting for devices: a slow light must not hold up a page. The context doesn't end with the request.

It is raised in the shared code of `pending.go`, not by each method. That needs the result of `untangle-server-flow` to say whether the scene changed, also when there is no device to tell. A refused change, a ping, a ruler, and a refresh that changes nothing on a device raise nothing.

Restoring the active scene on startup raises one too, a page can be open by then. Leaving it on shutdown doesn't.

`Scenes.AfterSceneChange` stays as it is for MQTT: it comes after the devices are done, in the order of the transitions, with the transition.

### A WebSocket path per kind of connection

| Path | Used by | Carries |
| --- | --- | --- |
| `/api/v1/screen/{screenId}/{connectionId}` (there already) | Screens: battle map, scenery, info board | The state of the screen itself, and actions on it |
| `/api/v1/pages/{connectionId}` | Pages: GM, journal, later the devices page | Which topics changed |

Everything live goes over a WebSocket, so there is one way it works: the same authentication, the same end with the session, the same way to reconnect. The two are apart because a screen connection belongs to one screen, with access checked for that screen, and a page shows none.

A page follows topics, which filter what it hears. Not a path per page: a page can need more than one topic (the journal page of a GM also shows what is on the info board), access depends on the topic, and a new page would need its own route.

The messages are in `pages/v1`. The page sends `Follow` with its topics, which replaces what it followed before. The server answers with `Following` or `Refused`, and sends `Changed` from then on.

Alternative: a connect stream (`UpdateService.Subscribe`), which was built first. It gives messages, errors and authentication for free, but was a second way to push next to the WebSocket, and holds one of the about 6 connections a browser allows over plain HTTP/1.1, so a handful of open tabs would block every other call.

### Topics

| Topic | Raised by | May follow, same as the call it is read with |
| --- | --- | --- |
| scene | `Scenes.AfterLiveChange` | GM (`SceneService.GetActive`) |
| journal of a campaign | `Journals.AfterChange` and `AfterNotesChange`, campaign deleted, members changed | Members and GMs (`JournalService.List`) |
| device statuses | `devices.Monitor` | GM (`SceneService.ListDeviceStatuses`) |
| devices | `DeviceService`, the screen connections | Admin (`DeviceService.List`) |

A topic the caller may not read refuses them all. The checks are in the handler of the message, as for every handler.

A page has one connection for all its topics. It closes it while the tab is hidden, as every signal costs a read, and opens it again when the tab is shown.

### The page reads once it follows

`Following` confirms it, and the page reads its data then. The same goes for every reconnect. So nothing gets lost between the first read and the subscription, or while the connection was gone, and the server doesn't have to remember signals.

A page drops an answer that was overtaken by a later one, as the journal page already does, and never overwrites what somebody is typing. That includes the answers to its own actions: a slow read that started before a variant switch must not put the old variant back.

### Slow pages and quick changes

`application/services/updates` keeps the set of changed topics per subscriber, and wakes its connection. Adding to a set never blocks, so a hook never waits for a page. The first signal goes out at once, the next ones at most twice a second, and the last change always gets one. A drag never reaches a page, as said above, and a page that shows positions later on gets a few reads out of it.

The service holds topics only, no data of other services.

### When it ends

- **With the session**: when the token expires or the session is revoked, like the screen WebSocket. They share that code and the `session-check-interval` setting. The page refreshes its token and connects again. A browser can't see why a connection was refused, so the page asks for a new token when it was: the server refusing that one means that the session is over
- **On losing access**: when a member is removed from a campaign, or the campaign is deleted, everyone who follows its journal is checked again, with the same check as for `Follow`, so that rule stays in one place. Who still may hears `Following` again, others `Refused`. A page that is refused reads once more, which clears it as it does now, and doesn't try again
- **On shutdown**: the service ends the subscriptions in `BeforeShutdown`, and the connections are closed as going away
- **Without a word**: the server sends `StillThere` when it had nothing to say for 30 seconds, as a page can't see the pings of the WebSocket protocol. A page that hears nothing for longer reconnects, for example after a laptop slept

Taking a member off a campaign needs an event, `Campaigns.AfterMembersChange`.

### Dropped devices

`devices.Monitor` compares the statuses with the last ones and signals when they differ. It does so:

- when a screen connects or disconnects, once the connection is off the list
- when an instruction succeeds or fails
- every 10 seconds, only while somebody is subscribed, for what only shows when asked: brokers, lights, an edited room file

That is one check for all pages, instead of one per page. The time of the last instruction alone is not a difference.

The hook for connections belongs to the screen connections, which are in `engine` until `move-screens-out-of-engine` is done. Adding it before that gives `engine` another import of `infrastructure`, so these tasks wait for it.

### Observability

- One trace per signal sent, `updates.Signal`, linked to the connection and with the topics: a trace of the connection itself would grow for as long as it lasts, like `authentication.CheckSession`, the periodic check of a session. `pages.Follow` for the message that asks for topics
- A metric for the open pages, `mechanus.page.connections`, next to the one for screen connections
- What a page follows, and the end of a connection, is logged at `Debug`; a session that ended it, and refused topics, at `Info`
- No secrets are involved: signals hold topics and campaign IDs

## Risks / Trade-offs

- [Every signal costs a read by each open GM page] → not for play on the battle map, at most twice a second, from one snapshot that doesn't read files under the lock (task group 3 of `untangle-server-flow`)
- [A private note that changes signals the journal to everyone who reads it] → notes have a hook of their own, so the info boards aren't composed again for them. Telling who may see a note would be a second place for that rule
- [A hidden entry that changes still signals the journal to players] → they learn that something changed, not what. The same shows from the order in which entries appear
- [The client is served from another port than the server, as by `just client dev`] → a WebSocket is accepted from pages of the same host name, whatever the port. That is also how far a browser shares the cookie with the token, so it opens nothing up

## Open Questions

None.
