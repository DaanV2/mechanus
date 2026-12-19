# Design

## Context

`add-gm-role` (archived) added `gm` between `user` and `operator`. Roles are global, not per campaign.

## Decisions

- A GM deletes any campaign, replacing the `add-gm-role` rule that only the owner and admins delete one
- Access to management follows the role alone; scoping users to specific resources is only for some game control
- A campaign's owner keeps managing their own campaign

## Open Questions

- Does per-screen access (`player_access` in the room, so players only open the screens marked for them) count as game control and stay, or go so that every signed-in user opens every screen again? It was dropped in discussion on the assumption that it wasn't built yet, but it is.
