# Design

## Context

Journals are per campaign. The Journals page (`/journals/?id=`) and the character journal
(`/journals/character/?campaign=&id=`) show the campaign journal filtered on the character's player, without a way to
add a note. Characters are listed per campaign; `List` without a campaign returns every character to GMs, which the GM
view uses. There is no way to read one character. See proposal.md.

## Decisions

### Notes on a character journal

Editing and deleting already follow the campaign journal. The character's player can also add a note there, to the
entries already listed; a first note on another entry is written on the campaign journal. Nobody else adds notes on a
character journal, since theirs would not be listed on it.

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

Routes are prerendered, so ids go in the query string: `/characters/` and `/characters/edit/?id=`. The navigation bar
links Characters for logged in users. The edit page links the existing
`/journals/character/?campaign=&id=`, which keeps reading the character from the campaign's list.

The token editor component is reused. The edit page shows its controls only when `can_manage` is true. The campaign
page only links the names of characters the caller can manage.

### Observability

- `Get` and `List` with `own` are reads: the automatic RPC and database spans cover them, no new spans.
- No new changes to log at `Info`; renaming, deleting and token changes are already logged.
- Failures: a database error answers internal and is logged once with the character or campaign id. Not found and
  permission errors are client mistakes, not logged as errors.
- No secrets are involved.

## Open Questions

None.
