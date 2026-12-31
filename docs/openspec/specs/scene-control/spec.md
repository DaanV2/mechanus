# scene-control Specification

## Purpose

Lets the GM run the room through scenes: pick the active scene, switch its variant, and have every bound device follow, while play changes are kept as scene state separate from the authored configuration.

## Requirements

### Requirement: One room per instance
The system SHALL serve exactly one room per running instance, read from the room file; a missing room file SHALL be treated as an empty room.

#### Scenario: No room file
- **WHEN** the server starts without a room file
- **THEN** it runs with an empty room and no device receives instructions

### Requirement: List scenes
The system SHALL let the GM list the available scenes with their variants, including in the GM view at `/views/game-master/`.

#### Scenario: GM opens the GM view
- **WHEN** a GM opens the GM view
- **THEN** the available scenes and their variants are listed

### Requirement: Activate a scene
The system SHALL let the GM activate a scene while a campaign is selected (see `campaign-sessions`), which saves the state of the previously active scene and instructs every bound device with the new scene's effective instructions.

#### Scenario: Activate
- **WHEN** the GM activates the `cave` scene
- **THEN** each device bound to a target of `cave` receives its instruction for the scene's current variant

### Requirement: Switch variant
The system SHALL let the GM switch the active scene's variant, re-instructing only the targets whose effective instruction changed.

#### Scenario: Night falls
- **WHEN** the GM switches the active scene from `day` to `night`
- **THEN** devices whose instruction differs between the variants are updated and the others are left alone

### Requirement: Get active scene state
The system SHALL return the active scene with its variant and entities on request.

#### Scenario: GM view reloads
- **WHEN** the GM view requests the active scene
- **THEN** it receives the active scene, its variant and its entities

### Requirement: Configuration is read-only at runtime
The system SHALL NOT modify authored scene or room configuration during play; every play change SHALL be stored as scene state holding only the difference from the configuration.

#### Scenario: Entity moved
- **WHEN** a token is moved during play
- **THEN** the scene's configuration files are unchanged and the move is recorded in scene state

### Requirement: Scene state is persisted on load and exit
The system SHALL load the current campaign's saved state of a scene when it is activated and save it when the scene is exited, including when the server shuts down.

#### Scenario: Shutdown with an active scene
- **WHEN** the server shuts down while a scene is active
- **THEN** the scene's state is saved, and restored when the server starts again

### Requirement: Reset a scene
The system SHALL let the GM reset the current campaign's state of a scene back to its configuration, discarding spawned entities, moves, visibility changes, overrides, cameras and the chosen variant.

#### Scenario: Reset button
- **WHEN** the GM presses reset on a scene in the GM view
- **THEN** that scene returns to its authored configuration and any bound devices are re-instructed if it is active

### Requirement: Live adjustments
The system SHALL let the GM change an instructed light target (on / off, brightness, colour) or music target (play / pause, volume) of the active scene during play, keeping every other field of the instruction, and SHALL store the result as a scene state override until it is dropped, the variant is switched or the scene is reset.

#### Scenario: Dim the lights
- **WHEN** the GM lowers the brightness of the `ceiling` target
- **THEN** only the devices of that target are instructed, and the adjustment is still there when the scene is activated again after another one

#### Scenario: Variant switch
- **WHEN** the GM switches to another variant
- **THEN** the adjustments are dropped

#### Scenario: Choosing the active variant
- **WHEN** the GM chooses the variant that is already active
- **THEN** the adjustments are kept

#### Scenario: Unknown target
- **WHEN** a light or music target without an instruction is adjusted
- **THEN** the request is refused and nothing changes

### Requirement: Custom presets
The system SHALL let the GM activate a preset of the active scene, making its payload the instruction of its custom target.

#### Scenario: Fog burst
- **WHEN** the GM presses the `Fog burst` preset
- **THEN** the devices of its target receive the payload and the preset is shown as active

### Requirement: Drop an adjustment
The system SHALL let the GM drop the adjustment of one target.

#### Scenario: Back to the scene's setting
- **WHEN** the GM drops the adjustment of the `ceiling` light
- **THEN** the light gets the active variant's instruction again and other adjustments stay

### Requirement: Scene control requires the GM role
The system SHALL only let users with the `gm` role, or a role that inherits it, activate scenes, switch variants, reset scenes, adjust targets live and use the GM entity controls.

#### Scenario: Player tries to switch variant
- **WHEN** a user below the `gm` role switches the active scene's variant
- **THEN** the system responds `PermissionDenied`

### Requirement: Scene state per campaign
The system SHALL store scene state per campaign + scene, keeping only the latest state; scenes themselves SHALL stay campaign-independent.

#### Scenario: Same scene, two campaigns
- **WHEN** two campaigns use the `tavern` scene
- **THEN** token moves in one campaign do not appear in the other

### Requirement: Place a character on the map
The system SHALL let the GM place a character in the active scene during play, which adds an entity with the character's token that the character's player controls. A character SHALL be on the map at most once per scene. Linking an existing entity to a character SHALL NOT change the entity's token.

#### Scenario: Place a character
- **WHEN** the GM places a player's character on the map
- **THEN** it is drawn with the character's token, and that player can move it

#### Scenario: Character already there
- **WHEN** the GM places a character that is already placed in the scene, or that an entity is linked to
- **THEN** it is refused

#### Scenario: Placed again after removal
- **WHEN** the GM removes a placed character and places it again
- **THEN** it is on the map again

#### Scenario: Character without a token
- **WHEN** the GM places a character that has no token
- **THEN** it is drawn as a placeholder, and its player can move it

#### Scenario: Link an existing entity
- **WHEN** the GM links the `guard` entity to a character
- **THEN** the character's player can move it and it still looks like the guard

### Requirement: State survives an unclean stop
The system SHALL save the state of the active scene while it is played, so that a server that stops without shutting down loses at most the last few seconds of changes.

#### Scenario: Power cut during play
- **WHEN** a token was moved a minute before the server loses power
- **THEN** after starting again the token is where it was moved to
