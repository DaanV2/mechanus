# Spec Delta

## MODIFIED Requirements

### Requirement: Only GMs manage assets
The system SHALL require a logged in user with at least the `gm` role to list, upload, rename and delete assets, except that a player SHALL be able to list, upload and delete images for the token of their own character. Those images SHALL be kept in a folder of that player and character, apart from those of every other character. Paired devices SHALL NOT be allowed to, and an upload SHALL NOT be authenticated by a cookie alone.

#### Scenario: Paired device
- **WHEN** a paired device tries to upload a file
- **THEN** it is refused

#### Scenario: Image for an own character
- **WHEN** a player uploads an image for the token of their own character
- **THEN** it is stored and can be used in the looks of that token

#### Scenario: Characters with the same name
- **WHEN** two players each have a character named `Robin` and both upload `token.png`
- **THEN** both images are stored and each character uses its own

#### Scenario: Image for another player's character
- **WHEN** a player uploads an image for the token of another player's character
- **THEN** it is refused
