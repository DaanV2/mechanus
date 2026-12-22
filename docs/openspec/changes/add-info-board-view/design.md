# Design

## Context

`ViewInfoBoard` already exists in the engine and proto and the screen driver passes it on, but screens draw nothing. Its content is the campaign journal (`campaign-journal` spec).

## Decisions

- The campaign is the scene config's `campaign_id`. Without one the board is empty. An entry of another campaign counts as unknown. Whether a session's campaign should take over is an open question in `add-campaign-sessions`.
- The board lists the titles of the entries that are not hidden and shows one handout: that entry's title, text and image. Notes are never on the board, it is a shared screen.
- The scene file names the starting handout with a `handout: <entry id>` field on the screen instruction, so variants can change it. The journal page shows each entry's ID.
- The GM picks or clears the handout during play from the journal page. The choice is scene state, the same for every info board of the scene, and a variant switch drops it (like other live adjustments).
- A hidden, deleted or unknown entry is never shown: picking one is refused, and one named by a scene file or hidden later leaves the board without a handout.
- `SceneService` reads the journal through a port and keeps a snapshot with the active scene. The snapshot is filled into the screen instruction like a battle map's entities, never stored. On a journal change it computes the previous instructions, swaps the snapshot and computes the next ones, so the transition re-instructs only info boards. Reading the journal inside `Scene.Instructions()` would show both sides the new content and detect no change.

## Observability

- Span: re-instructing the screens after a journal change, marked failed when it fails.
- Info: the GM picking or clearing a handout, with user, scene and entry IDs.
- Failures: the journal can't be read while instructing a screen; a scene file naming an entry that isn't there (`Warn`, with scene and entry IDs).
- Keep out of logs and spans: titles and text.

## Open Questions

None.
