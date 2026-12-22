# Design

## Context

Campaigns, their members and characters are stored in the database and served by `campaigns/v1`. There is no player view yet (`add-player-view`), and scene state is not tied to a campaign (`add-campaign-sessions`). A scene file can already name a campaign (`campaign_id`).

## Decisions

- One entry type. There is no quest type, status or objectives: a quest or a handout is just an entry.
- The journal is campaign data in the database, not scene configuration or scene state: it outlives scenes and is edited during play.
- Only GMs (`gm` role or higher) create, edit, delete, hide and unhide entries, and see hidden entries and private notes. Owning a campaign is not enough: any user can create one. GMs see the journal of every campaign.
- A note is private (its author and GMs) or shared (every member who sees the entry). The author chooses, can change it later, and a new note starts private.
- Only the author edits a note. The author and GMs can delete it.
- Hidden entries are never sent to other members, including their notes and images. Unhiding brings the notes back.
- Text is plain text, line breaks kept. No markdown or rich text. A title is at most 200 characters, an entry 20000, a note 5000.
- An image is a reference to a shared asset, uploaded in the asset browser. Scene assets belong to one scene, the journal does not.
- An entry is visible unless it is marked hidden. The create form has the flag, so a GM can prepare an entry out of sight.
- The journal page reads the journal again every 10 seconds, like the device statuses; no push channel.
- Deleting an entry also deletes its notes (soft delete, as other models).

## Observability

- Spans: automatic RPC and database spans are enough, no multi-step work or calls out of the process.
- Info: entry created / updated / deleted / hidden / unhidden and note created / deleted, with user, campaign, entry and note IDs.
- Failures: unknown campaign, entry or asset, and refused access, which are client mistakes and not `Error`s; database errors.
- Keep out of logs and spans: titles, text and notes.

## Open Questions

None.
