# Spec Delta

## ADDED Requirements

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

## MODIFIED Requirements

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
