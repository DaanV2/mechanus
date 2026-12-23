# Proposal

## Why

Parking lot (no milestone). Screens are told about every change, the pages people work on are not:

- The GM page only shows what its own GM did. When a second GM (or the same one in another tab) switches the variant or campaign, hides an entity or locks movement, it shows the old state until the next action or a reload
- The GM page and the journal ask again every 10 seconds, the devices page every 5, so a dropped device or a revealed entry takes that long to show (the first from #561)

On the server only a new scene or variant tells others that something happened (`OnSceneChange`). A move, a fog change or a hidden entity doesn't.

## What Changes

- Every change to the scene being played raises one event, a change that failed raises none
- Pages of signed-in users have a WebSocket of their own while they are visible, that says what changed and not how. The page then reads it again with the call it already uses, so who may see what stays in one place
- The GM page, the journal and the devices page use it instead of polling
- Replaces `push-device-statuses`, which only covered the device statuses

## Capabilities

### New Capabilities

- `live-updates`: pages that are open follow what others change

### Modified Capabilities

- `device-drivers`: a device that drops out shows on an open GM page
- `screen-connection`: a WebSocket is accepted from another port of the same host
- `campaign-journal`: the journal page follows changes, and losing access to the campaign

## Impact

- New `pages/v1` proto, the WebSocket path for pages, and `application/services/updates`
- `SceneService`, `campaigns.Service`, `devices.Monitor`, `DeviceService`, the screen connections, `components`
- Client: the GM, journal and devices pages
- After task groups 1 to 3 of `untangle-server-flow`. The device tasks also come after `move-screens-out-of-engine`
- `save-state-during-play` builds on the same event, `add-event-api` can
