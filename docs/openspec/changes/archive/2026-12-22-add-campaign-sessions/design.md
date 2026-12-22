# Design

## Context

Scene state is currently saved per scene only.

## Decisions

- A session has no start / end lifecycle
- Only the latest scene state per campaign + scene is kept, overwritten on exit; no history
- A campaign must be selected to activate or reset a scene; there is no campaign-less play
- The server plays one campaign at a time, picked by a GM. Deleting it leaves no campaign selected
- A scene that is no longer configured is skipped when its campaign is resumed; the session keeps its ID

## Risks / Trade-offs

- Existing scene state has no campaign → dropped: breaking changes need no migration before 1.0
- A campaign without an active scene leaves the devices as they were → `handle-released-targets`
- State is saved on load and exit only, so a crash loses the play since → `save-state-during-play`
- The info board used the scene file's `campaign_id`. Decided: it shows the journal of the campaign being played, and `campaign_id` picks nothing anymore
