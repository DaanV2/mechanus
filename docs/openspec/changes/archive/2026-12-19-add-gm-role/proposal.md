# Proposal

## Why

Cross-cutting: unblocks the M0 screen access item and revisits M5 campaign decisions. Several decisions were explicitly made "until a GM role exists": any logged-in user may run scenes and move tokens, only admins create invites, only the campaign owner and admins manage a campaign, and users may open every screen. A GM role lets those rules tighten without making every GM an admin.

## What Changes

- New `gm` role, granted by admins
- Scene control (activate, switch variant, reset, entity controls, live adjustments) limited to GMs and admins
- Managing assets (list, upload, rename, delete) limited to GMs and admins
- GMs can create invites (and only see their own); an invite can carry a campaign so the new account joins it on sign-up
- GMs manage every campaign, alongside the owner and admins
- Per-screen access: screens belong to the room, and users without the role only open screens the room marks with `player_access`

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `user-management`: adds the GM role and GM-created invites that can carry a campaign
- `scene-control`: scene control requires the GM or admin role
- `screen-connection`: users only open screens they are allowed to see
- `campaigns`: GMs manage every campaign
- `asset-management`: managing assets requires the GM or admin role

## Impact

- Roles and policy checks in every scene, asset, invite and campaign handler
- GM view and admin role management UI
- Breaking: existing users who run scenes need the `gm` role after the upgrade, without a migration
