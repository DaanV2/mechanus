# Proposal

## Why

Milestone M3 (Live play on the battle map). A campaign has nowhere to keep quests, clues and handouts, and players can't write anything down. A journal covers all of it with one kind of entry, and gives the info board (`add-info-board-view`) its content.

## What Changes

- Campaign journal of entries: title, text, optional image and a hidden flag
- Those who manage the campaign write the entries; hidden entries are not shown to other members
- Members add notes to entries, each private or shared, chosen by its author
- A journal page per campaign, usable on a phone

## Capabilities

### New Capabilities

- `campaign-journal`: entries, notes, who sees them and the journal page

### Modified Capabilities

None.

## Impact

- database models and repositories, application service, `campaigns/v1` proto, client campaign routes
