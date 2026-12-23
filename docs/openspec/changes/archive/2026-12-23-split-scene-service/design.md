# Design

## Context

- `SceneService` caches `board`, `ruler` and `looks`. They are loaded together in `Activate`, `Reset`, `switchCampaign` and `AfterInitialize`, and refreshed one by one in `JournalChanged`, `CampaignUpdated`, `CharacterTokenChanged`, `ShowHandout` and `PlaceCharacter`.
- `change` finds what to send by building the instructions before and after a mutation. That only works because the caches hold still in between.
- Live changes (token moves, camera, fog) go through a `BattleMapDriver` and skip the instructions, so the map isn't sent again. Pings and rulers do too, but they are not part of any instruction.
- `DeviceMonitor.Track` limits how long `OutputDriver.Apply` takes. Battle map drivers are not tracked; the only one is the screen driver, which queues messages in memory.
- An active scene only changes devices on a change. A device that failed is not retried until its instruction changes.

## Goals / Non-Goals

**Goals:**

- Nothing outside the composer knows which data an instruction is made of
- No lock is held while a device is being instructed
- Every step can be merged on its own with the tests passing

**Non-Goals:**

- A general event bus, or splitting the `scenes` package further
- Retrying failed devices, or instructing a device that is bound during play
- Acting on released targets (`handle-released-targets`) or saving during play (`save-state-during-play`)

## Decisions

### Three types in the `scenes` package

| Type | Owns | Doesn't know |
| --- | --- | --- |
| `SceneService` | lock, current campaign, active scene, `sent` instructions, stores | where journal, ruler and looks come from; drivers |
| `Composer` | the journal, ruler and character readers | what is active, devices |
| `Dispatcher` | room store, output drivers, battle map drivers, a queue per device | scenes and campaigns |

`NewSceneService(configs, states, composer, dispatcher)`. The journal, campaign and character services are built before the scene service and don't need it, so there is no cycle that calls for setters. Readers left out give empty boards, default rulers and placeholders, as now, which keeps tests short.

They stay in one package: they change together, and new packages would only move the imports around.

### The composer reads when it composes

`Compose(ctx, campaignID, scene)` returns the complete instructions. It reads the journal only when a screen shows an info board, and the ruler and looks only when one shows a battle map.

The reads don't stop when the request is cancelled (`context.WithoutCancel`). Otherwise a closed browser tab would look like an unreadable journal, and empty the boards.

When something can't be read the result is as now: empty boards, the default ruler, placeholders, and one logged error. `Preview` uses the same composer, so it also gets the campaign's ruler.

Alternative: keep the copies and load them in one place. It is a smaller change, but the stale copies, and the need to be told about them, stay.

### Compare with what was last sent

`SceneService` keeps `sent`: the instructions the devices were last told to follow. A change mutates the scene, composes, compares with `sent`, then stores the result as `sent`. Activating, resetting and switching campaign compare with nothing, so every device is instructed, as now.

A live change copies the live fields (`Positions`, `Camera`, `Fog`) of the battle map screens from the scene into `sent`. Without it, the next change would send the whole map again. This needs no reads: the scene knows these fields itself.

`sent` is updated when the instructions are queued, also if a device fails later. That matches today: a failed device waits for its next change.

`sent` lives in the session and not in the dispatcher, as it has to change together with the scene, under the same lock. `ActiveInfoBoard` reads it as well.

### One refresh

`Refresh(ctx, campaignID)` does nothing for a campaign that isn't being played, and is a change without a mutation otherwise. The journal and campaign hooks call it directly. `CharacterTokenChanged` stays as a thin check that the character is in the active scene, as the character hook has no campaign.

`CampaignDeleted` first empties the info boards in `sent`, sends that, and then stops playing the campaign. It doesn't use `Refresh`: a deleted campaign can't be read, so that would log an error and send the battle maps again with the default ruler. The order now lives with the one that needs it, so `campaigns.Service.OnJournalGone` goes away.

### A queue per device

Under the session lock the service composes, updates `sent`, reads the room and hands the dispatcher the work. The dispatcher appends it to the queue of each device and returns a handle. The lock is released, and the caller waits on the handle for the device errors it reports, as now.

- Appending under the session lock gives the order; a queue per device keeps it. A device's queue is worked off by one goroutine, that ends when the queue is empty.
- Instructions and live changes share the queue, so a token move can't overtake the map it belongs to.
- Queued work, and reading the room for it, runs without the cancellation of the request. `sent` already says the device has it, so dropping it would leave the device wrong until its next change. The per-instruction timeout still applies.
- The hooks wait for the devices they changed. A journal edit therefore waits for screens with an info board, not for a light.

Alternative: a lock per device instead of a queue. Go doesn't promise the order in which waiting goroutines get a lock, so two quick changes could arrive swapped.

Alternative: don't wait for devices at all. The GM would no longer see which devices failed in the answer.

### Scene events are a hook

`OnSceneChange(events.Hookfn[*scenes.Transition])` replaces `SceneListener`. Events are called after the devices of their transition were instructed, in the order of the transitions. A later transition can be done first: its caller doesn't wait, but leaves the event for the caller of the earlier one. Waiting would make a change of only screens as slow as the light of the change before it.

Events run without the cancellation of the request, as they may be called by another one. The MQTT driver limits its own publish.

### Shutting down

`BeforeShutdown` saves the scene and then waits for the queues to be empty, so the last instruction isn't lost. It gives up when its context ends. Startup stops waiting for the devices of the restored scene when its context ends, so a device that never answers can't keep the server from starting.

### Observability

- `scenes.Refresh` replaces the spans `scenes.RefreshInfoBoards`, `scenes.RefreshRuler` and `scenes.RefreshCharacterToken`, with `campaign.id` and `scene.id`
- New `scenes.Compose` span, so slow or failed reads show up; `scenes.Dispatch` stays and now includes waiting for the queue
- Failures: a source that can't be read is an `Error` (composer), devices that can't be updated a `Warn` (refresh), giving up on the queues at shutdown a `Warn`
- Nothing new at `Info`: the services log who changed the journal, campaign or character
- Titles and texts of journal entries stay out of logs and spans

## Risks / Trade-offs

- [A live change that isn't copied into `sent` makes the next change reload the map] → a test per kind of live change: make it, then change something else, and expect no battle map instruction
- [Every change that shows a board or map now reads the database] → a few indexed local reads per GM action; token, camera and fog moves read nothing
- [A database failure during play now shows placeholders or an empty board on the next change, where a copy hid it] → logged as an error, and the next change or refresh repairs it
- [Queues introduce goroutines and new races] → the queue lands last and on its own, tested with drivers that block until told, and with the race detector
- [A queue grows while a device is slow] → callers wait for their own work, and every instruction has a timeout

## Migration Plan

Three steps, each its own commit with passing tests: composer and refresh, dispatcher without changed timing, then queues. Only the last changes behaviour and can be reverted alone. No stored data changes.
