# Design

## Context

Builds on fog of war and token control. See proposal.md.

## Decisions

- Derived server-side per user, not filtered on the client

## Open Questions

- Whether a player's personal screen gets a target per player or a role-based view derived from the battle map (scenes.md open question)
- Screen access is now per room device (`player_access`): a derived screen per player needs its own access rule, so players open theirs and not each other's
