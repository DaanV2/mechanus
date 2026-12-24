# Proposal

## Why

Milestone M5 (Sessions & campaigns). A player's characters are only listed on the page of each campaign, and there is
no place to read back what one character's player noted down. Players need one page with their own characters, and one
to get from a campaign to its journals.

## What Changes

- A Characters page with the caller's own characters and their campaign
- A character edit page with what can be changed today (rename, token, images, delete) and a button to the character's
  journal
- The campaign page links a character's name to the edit page, instead of its inline token, rename and delete controls
- A character journal: the notes the character's player wrote on the journal entries of that campaign
- A Journals page: pick a campaign, then open its journal or a character journal with notes the caller may see
- `CharacterService` gets `Get`, and `List` can be limited to the caller's own characters

Not part of this change: standalone entries written by players, new character fields, and any change to who sees a note.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `campaigns`: the Characters page, the character edit page and reading one character
- `campaign-journal`: character journals and the Journals page

## Impact

- `campaigns/v1` character proto, the character gRPC handler and repository
- client: new `characters` and `journals` routes, the navigation bar, the campaign page's character list
- `tests/browser/general/campaigns/characters.spec.ts` uses the controls that move to the edit page
- `docs/journal.md`
