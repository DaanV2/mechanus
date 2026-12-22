# user-management Specification

## Purpose

Lets admins create and manage accounts and roles, and invite players who then choose their own credentials.

## Requirements

### Requirement: Role hierarchy
The system SHALL order the user roles `viewer` < `user` < `gm` < `operator` < `admin`, and a user holding a role SHALL pass every check for that role and for the roles below it. Roles belong to the account and SHALL apply across all campaigns. The client SHALL follow the same order when it decides what to show. The `device` role of paired devices is outside this order and SHALL NOT be assignable to a user.

#### Scenario: Higher role passes a lower check
- **WHEN** a user with only the `operator` role calls an endpoint that requires the `gm` role
- **THEN** the request is allowed

#### Scenario: Lower role fails a higher check
- **WHEN** a user with only the `user` role calls an endpoint that requires the `gm` role
- **THEN** the system responds `PermissionDenied`

#### Scenario: Assigning the device role
- **WHEN** an admin grants a user the `device` role
- **THEN** the system rejects the request

### Requirement: Admin user list
The system SHALL let admins list all user accounts on the `/users` page. GMs SHALL be able to list the names of all accounts, without their roles.

#### Scenario: Admin opens users
- **WHEN** an admin opens `/users`
- **THEN** every account is listed with its roles

#### Scenario: GM lists accounts
- **WHEN** a GM who is not an admin requests the user list
- **THEN** every account is returned without its roles

#### Scenario: Non-admin is refused
- **WHEN** a user without the gm role requests the user list
- **THEN** the system responds `PermissionDenied`

### Requirement: Admin account management
The system SHALL let admins create accounts, reset a user's password and grant or remove roles.

#### Scenario: Create account
- **WHEN** an admin creates an account with a username and password
- **THEN** the new user can log in with those credentials

#### Scenario: Change roles
- **WHEN** an admin grants a user the admin role
- **THEN** that user can call admin-only endpoints with their next token

### Requirement: Single-use invites
The system SHALL let GMs and admins create an invite link, also shown as a QR code, that can be used once and expires after a chosen duration: 7 days by default and at most 30 days. Only admins SHALL list and revoke the invites of others.

#### Scenario: Create invite
- **WHEN** a GM creates an invite with the default expiry
- **THEN** the system returns a link valid for 7 days

#### Scenario: Expiry above maximum
- **WHEN** a GM requests an invite valid for more than 30 days
- **THEN** the invite expires after 30 days

#### Scenario: Another GM's invite
- **WHEN** a GM revokes an invite someone else created
- **THEN** the system answers that there is no such invite

### Requirement: Sign up through an invite
The system SHALL let the holder of a valid invite pick their own username and password on `/users/signup?invite=<id>`, creating an account with the `user` role and consuming the invite.

#### Scenario: Use invite
- **WHEN** someone opens a valid invite link and submits credentials
- **THEN** an account with the `user` role is created and the invite can no longer be used

#### Scenario: Expired or used invite
- **WHEN** someone opens an expired or already used invite
- **THEN** sign-up is refused

### Requirement: GM role
The system SHALL support a `gm` role that admins can grant and remove, ranked below `operator` and `admin`, which keep every permission a GM has.

#### Scenario: Grant GM
- **WHEN** an admin grants a user the `gm` role
- **THEN** that user can control scenes with their next token

### Requirement: GM invites carry a campaign
The system SHALL let an invite name a campaign the new account joins on sign-up.

#### Scenario: Invite into a campaign
- **WHEN** a GM creates an invite naming a campaign and someone signs up with it
- **THEN** the new account has the `user` role and is a player in that campaign
