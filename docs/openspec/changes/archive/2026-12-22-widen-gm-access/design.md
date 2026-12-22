# Design

## Context

`add-gm-role` (archived) added `gm` between `user` and `operator`. Roles are global, not per campaign.

## Decisions

- A GM deletes any campaign, replacing the `add-gm-role` rule that only the owner and admins delete one
- Access to management follows the role alone; scoping users to specific resources is only for some game control
- A campaign's owner keeps managing their own campaign
- Per-screen access (`player_access`) counts as game control and stays as it is
