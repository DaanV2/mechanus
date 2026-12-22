# Spec Delta

## ADDED Requirements

### Requirement: Every authored field can be edited
The editor SHALL have a control for every field of a scene file.

#### Scenario: Add a preset
- **WHEN** the GM adds a preset to a custom target in the editor
- **THEN** the scene's file contains it and the GM view shows its button when the scene is active

### Requirement: Delete a scene in the app
The system SHALL let the GM delete a scene's config file from the app after a confirmation. Scenes of content packs SHALL NOT be deleted.

#### Scenario: Delete a scene
- **WHEN** the GM confirms deleting a scene
- **THEN** its file is removed and it is no longer listed
