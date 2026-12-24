# scene-authoring Specification

## Purpose

Lets the GM create, edit and preview scenes, variants and the room setup in the app, saving to the authored configuration files.

## Requirements

### Requirement: Edit scenes in the app
The system SHALL let the GM create and edit a scene's entities, base instructions per target, and variants, saving them to the scene's config file.

#### Scenario: Add a variant
- **WHEN** the GM adds a `night` variant in the scene editor
- **THEN** the scene's config file contains the variant and it can be activated

### Requirement: Edit the room in the app
The system SHALL let the GM edit the room's devices and target bindings, saving them to the room config file.

#### Scenario: Add a light
- **WHEN** the GM adds a light device to the room
- **THEN** the room config file lists it and scenes can target it

### Requirement: Preview without activating
The system SHALL let the GM preview a scene or variant without activating it or instructing any device.

#### Scenario: Preview a variant
- **WHEN** the GM previews the `storm` variant
- **THEN** the GM sees what each target would show while room devices keep the active scene

### Requirement: Saving does not lose or overwrite authored work
Saving SHALL keep every field of the file, including those the editor has no control for. The system SHALL refuse to save over a file that changed since it was read, to create a scene whose ID is taken, and to change a scene of a content pack. An invalid configuration SHALL be refused without writing.

#### Scenario: Edited by hand in the meantime
- **WHEN** the file is changed on disk after the editor read it and the GM saves
- **THEN** the save is refused and the file keeps the change made by hand

#### Scenario: Pack scene
- **WHEN** the GM opens a scene of a content pack in the editor
- **THEN** it can be previewed but not saved

### Requirement: Only the GM authors scenes
The system SHALL refuse reading, saving, deleting and previewing scene and room configuration to anyone without the GM role.

#### Scenario: A player opens the room editor
- **WHEN** a user without the GM role asks for the room configuration
- **THEN** the request is denied

### Requirement: Every authored field can be edited
The editor SHALL have a control for every field of a scene file, and SHALL offer the images, videos and battle map files of the scene's folder, the shared folder and the content packs' shared folders for an asset. It SHALL ask before unsaved changes are left.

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
