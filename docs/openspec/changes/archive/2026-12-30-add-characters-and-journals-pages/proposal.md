# Proposal

## Why

Milestone M5 (Sessions & campaigns). A player's characters are only listed on the page of each campaign, mixed with
everyone else's. Players need one page with their own characters, and from a character a way to its journal.

The Journals page and the character journals already exist. What is left there is that a character journal can't be
written on: a player has to go to the campaign journal to add to a note thread.

## What Changes

- A Characters page with the caller's own characters and their campaign
- A character edit page with what can be changed today (rename, token, images, delete) and a button to the character's
  journal
- The campaign page links a character's name to the edit page, instead of its inline token, rename and delete controls
- On their own character's journal, the player can add a note to a listed entry
- `CharacterService` gets `Get`, and `List` can be limited to the caller's own characters

Not part of this change: standalone entries written by players, new character fields, and any change to who sees a note.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `campaigns`: the Characters page, the character edit page, reading one character and listing your own
- `campaign-journal`: adding a note on your own character journal

## Impact

- `campaigns/v1` character proto, the character gRPC handler and repository
- client: new `characters` routes, the navigation bar, the campaign page's character list, the character journal page
- `tests/browser/general/campaigns/characters.spec.ts` and `journals.spec.ts`
- `docs/journal.md`, `docs/configuration/tokens.md`
