# Design

## Context

Journals are per campaign. `JournalService.List` already returns only what the caller may see, with the author of every
note. Characters are listed per campaign; `List` without a campaign returns every character to GMs, which the GM view
uses. There is no way to read one character. See proposal.md.

## Decisions

### A character journal is a filter of the campaign journal

The client reads the character (`CharacterService.Get`) and the campaign journal (`JournalService.List`), and shows the
entries that have a note with `author_id` equal to the character's `owner_id`, with only those notes. Nothing is stored
and there is no journal RPC or storage change: visibility stays decided in one place. Two characters of one player show
the same journal. A separate RPC would only save sending entries the caller may read anyway.

### Notes on a character journal

Editing and deleting follow the campaign journal (`can_edit`, `can_delete`). The character's player can also add a note
there, to the entries already listed; a first note on another entry is written on the campaign journal. Nobody else adds
notes on a character journal, since theirs would not be listed on it.

### Server changes

- `ListCharactersRequest` gets `bool own`. With it, `List` returns the caller's characters, of one campaign or of all of
  them, leaving out campaigns the caller can't see (not a member and not a GM) and deleted ones. It needs the same role
  as listing a campaign's characters, not `gm`. An empty `campaign_id` without `own` keeps its meaning.
- `Get` returns a character to whoever can see its campaign, so members can open each other's character journal;
  `can_manage` says who may change it. An unknown character and one of a campaign the caller can't see both answer not
  found.
- Policies are checked in the handler. No new dependency between services: campaign names come from
  `CampaignService.List` and player names from the campaign's members, both read by the client.

### Players who left a campaign

No new rule: what already applies to the campaign applies to its characters and journals. They are gone for the player
and come back when the player is added again. GMs and members still see the character and the notes they may see.

### Pages

Routes are prerendered, so ids go in the query string: `/characters/`, `/characters/edit/?id=`,
`/characters/journal/?id=` and `/journals/?campaign=`. The navigation bar links Characters and Journals for logged in
users. The Journals and character journal pages follow the `journal` topic and read the journal and characters again
on a signal, which also covers being removed from the campaign. Characters have no topic of their own.

The token editor and notes components are reused. The edit page shows its controls only when `can_manage` is true. The
campaign page only links the names of characters the caller can manage.

### Observability

- `Get` and `List` with `own` are reads: the automatic RPC and database spans cover them, no new spans.
- No new changes to log at `Info`; renaming, deleting and token changes are already logged.
- Failures: a database error answers internal and is logged once with the character or campaign id. Not found and
  permission errors are client mistakes, not logged as errors.
- No secrets are involved.

## Open Questions

None.
