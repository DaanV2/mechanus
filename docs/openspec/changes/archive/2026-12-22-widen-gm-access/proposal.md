# Proposal

## Why

Access follows the role alone: users are not scoped to specific resources, except for some game control. The GM role shipped with one rule that doesn't follow this (only a campaign's owner and admins delete it), and two places still don't treat roles as one inherited line.

## What Changes

- GMs, and the roles above them, can delete any campaign
- The `device` role of paired devices can no longer be assigned to a user
- The client compares roles by their order instead of matching the name `admin`

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `campaigns`: GMs delete campaigns too
- `user-management`: `device` is not an assignable role

## Impact

- Campaign delete check, `UserService.SetRoles`, client role checks
