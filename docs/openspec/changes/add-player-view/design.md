# Design

## Context

Builds on fog of war and token control. See proposal.md.

## Decisions

- Derived server-side per user, not filtered on the client

## Open Questions

- Are shared assets kept from players? A hidden journal entry's image address is not sent, but every asset is served to whoever asks for it.

- Fog of war withholds tokens, but every screen loads the whole map image and the fog shapes, so a modified client can see the map under the fog. Should the server send a masked image, or is that accepted?

- Whether a player's personal screen gets a target per player or a role-based view derived from the battle map (scenes.md open question)
- Screen access is now per room device (`player_access`): a derived screen per player needs its own access rule, so players open theirs and not each other's
