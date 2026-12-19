# Spec Delta

## RENAMED Requirements

- FROM: `### Requirement: Only users manage assets`
- TO: `### Requirement: Only GMs manage assets`

## MODIFIED Requirements

### Requirement: Only GMs manage assets
The system SHALL require a logged in user with the `gm` or `admin` role to list, upload, rename and delete assets. Paired devices SHALL NOT be allowed to, and an upload SHALL NOT be authenticated by a cookie alone.

#### Scenario: Paired device
- **WHEN** a paired device tries to upload a file
- **THEN** it is refused

#### Scenario: Player tries to delete an asset
- **WHEN** a user without the `gm` or `admin` role deletes an asset
- **THEN** it is refused and the asset is unchanged
