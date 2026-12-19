# Spec Delta

## ADDED Requirements

### Requirement: Scene control requires the GM role
The system SHALL only let users with the `gm`, `operator` or `admin` role use the scene API (listing scenes, reading the active scene and device statuses, activating, switching variant, reset and the entity controls, moving included), answering `PermissionDenied` otherwise.

#### Scenario: Player tries to switch variant
- **WHEN** a user without the `gm` role switches the active scene's variant
- **THEN** the system responds `PermissionDenied`

#### Scenario: Player reads the active scene
- **WHEN** a user without the `gm` role requests the active scene
- **THEN** the system responds `PermissionDenied`, so hidden entities stay secret

## MODIFIED Requirements

### Requirement: List scenes
The system SHALL let a GM list the available scenes with their variants, including in the GM view at `/views/game-master/`.

#### Scenario: GM opens the GM view
- **WHEN** a GM opens the GM view
- **THEN** the available scenes and their variants are listed

### Requirement: Activate a scene
The system SHALL let a GM activate a scene, which saves the state of the previously active scene and instructs every bound device with the new scene's effective instructions.

#### Scenario: Activate
- **WHEN** the GM activates the `cave` scene
- **THEN** each device bound to a target of `cave` receives its instruction for the scene's current variant

### Requirement: Switch variant
The system SHALL let a GM switch the active scene's variant, re-instructing only the targets whose effective instruction changed.

#### Scenario: Night falls
- **WHEN** the GM switches the active scene from `day` to `night`
- **THEN** devices whose instruction differs between the variants are updated and the others are left alone
