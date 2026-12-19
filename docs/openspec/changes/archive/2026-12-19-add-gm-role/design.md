# Design

## Context

Security checks live in the message handlers (see `move-security-checks-into-handlers`), so the GM checks go there too. Today campaigns have an owner (`Campaign.OwnerID`) that stands in for a GM.

## Decisions

- `gm` is a role next to `admin` and `user`; admins keep every GM permission
- Roles stay one ranking: `admin` > `operator` > `gm` > `user` > `viewer`, so operators keep every GM permission
- GM is a global role on the account, not per campaign: scenes are not tied to a campaign until `add-campaign-sessions` exists
- Screens belong to the room: GMs and admins open every screen, a paired device its own, and other users only the screen devices the room marks as open to players
- Invites given out by a GM still create `user` accounts; a GM cannot hand out the `gm` or `admin` role

## Risks / Trade-offs

- Existing users lose scene control on upgrade → accepted: before 1.0.0 breaking changes need no migration or upgrade note
