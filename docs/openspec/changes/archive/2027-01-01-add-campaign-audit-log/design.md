# Design

## Context

The event bus tells what happened but not who did it. Messages of the event API are kept in memory only.

## Decisions

- **Logged**: scene activations, variant switches and which campaign is played; event API messages; edits of campaigns
  and their members, characters and journal entries. Not battle map moves, journal notes, or the text of entries.
- **Storage**: JSON lines in `<state dir>/campaigns/<campaign id>/logs/<start time>.log`, next to the database, so containers keep them. A new
  file above 10 MB, nothing is deleted, also not with the campaign. No database table.
- **Reading**: the files only, no page or API. Access is who can read the state folder of the server, which is meant to
  be the GM.
- **Who**: taken from the context of the event, which every hook gets from the request that made the change.
- **Events**: an `AfterEdit` event per group says what was done to what. The existing events stay as they are, as their
  listeners only need to know that something changed.
