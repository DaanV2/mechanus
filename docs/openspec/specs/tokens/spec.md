# tokens Specification

## Purpose

Tokens say how something looks on a battle map: named looks with art and a size, defined as shared tokens, on a character or in a scene.

## Requirements

### Requirement: Token definitions
The system SHALL support token definitions with a name and one or more looks, each with art and a size on the grid. A token SHALL be drawn with its first look unless another one is chosen.

#### Scenario: Token with several looks
- **WHEN** the `druid` token has the looks `normal`, `bear` and `wolf`
- **THEN** it is drawn as `normal` until another look is chosen

### Requirement: Where tokens are defined
The system SHALL let tokens be defined as shared tokens, on a character, and in a scene, and SHALL let a scene's entities use a token from any of them.

#### Scenario: Shared token
- **WHEN** two scenes have an entity that uses the shared `goblin` token
- **THEN** both draw it with the same art and size

#### Scenario: Shared token in a nested folder
- **WHEN** the GM puts `goblin.yaml` in `tokens/monsters/`
- **THEN** it can be used as the token `monsters/goblin`

#### Scenario: Same file name in two folders
- **WHEN** there are token files `tokens/monsters/guard.yaml` and `tokens/people/guard.yaml`
- **THEN** they are two tokens, `monsters/guard` and `people/guard`

#### Scenario: Scene token
- **WHEN** a scene defines its own `innkeeper` token
- **THEN** the entities of that scene can use it, and other scenes can't

#### Scenario: Character in another scene
- **WHEN** an entity uses the token of a player's character
- **THEN** it is drawn with the character's looks, whichever scene it is in

### Requirement: Tokens of content packs
The system SHALL read shared tokens from the `tokens` folder of every content pack, identified by `<pack id>:<token id>`. A file in a pack SHALL be able to refer to the pack's tokens without naming the pack, and SHALL NOT be able to refer to another pack's.

#### Scenario: Reference within a pack
- **WHEN** a scene of a pack refers to a token of the same pack by its plain ID
- **THEN** the pack's token is used, also when the GM has a token with that ID

#### Scenario: Remove a pack
- **WHEN** the GM deletes the folder of a pack
- **THEN** its tokens are no longer available, and the GM's own tokens are unchanged

### Requirement: Edit a character's token
The system SHALL let the owner of a character and GMs edit the character's token, and refuse everyone else.

#### Scenario: Owner adds a look
- **WHEN** a player adds a `bear` look to the token of their own character
- **THEN** the look is stored with the character

#### Scenario: Another player's character
- **WHEN** a member who is not a GM edits the token of another member's character
- **THEN** the request is refused

### Requirement: Edit shared tokens in the app
The system SHALL let GMs create, change and delete their own shared tokens in the app, stored as the same files that can be edited by hand. Tokens of content packs SHALL NOT be editable.

#### Scenario: Create a token
- **WHEN** the GM saves a new token `monsters/goblin`
- **THEN** it is stored as a file in `tokens/monsters/` and can be used by scenes

#### Scenario: Not a GM
- **WHEN** a player tries to change a shared token
- **THEN** it is refused

#### Scenario: ID in use
- **WHEN** the GM creates a token with the ID of an existing one
- **THEN** it is refused and the existing token is unchanged
