# Spec Delta

## ADDED Requirements

### Requirement: Every authored field can be edited
The editor SHALL have a control for every field of a scene file, and SHALL offer the images, videos and battle map files of the scene's and the shared folder for an asset. It SHALL ask before unsaved changes are left.

#### Scenario: Add a preset
- **WHEN** the GM adds a preset to a custom target in the editor
- **THEN** the scene's file contains it and the GM view shows its button when the scene is active

#### Scenario: Leave with unsaved changes
- **WHEN** the GM changes a field and leaves the editor without saving
- **THEN** the editor asks first, and staying keeps the change

### Requirement: Delete a scene in the app
The system SHALL let the GM delete a scene's config file from the app after a confirmation, together with the state and resume point every campaign saved of it. Its asset folder SHALL stay. Scenes of content packs, the scene being played and a file that changed since it was read SHALL NOT be deleted.

#### Scenario: Delete a scene
- **WHEN** the GM confirms deleting a scene
- **THEN** its file is removed and it is no longer listed

#### Scenario: Delete the scene being played
- **WHEN** the GM deletes the scene that is being played
- **THEN** the delete is refused and the file stays

#### Scenario: Reuse the ID of a deleted scene
- **WHEN** a scene is created with the ID of a deleted one and activated
- **THEN** it starts as configured, without the deleted scene's state

## MODIFIED Requirements

### Requirement: Only the GM authors scenes
The system SHALL refuse reading, saving, deleting and previewing scene and room configuration to anyone without the GM role.

#### Scenario: A player opens the room editor
- **WHEN** a user without the GM role asks for the room configuration
- **THEN** the request is denied
