# Spec Delta

## ADDED Requirements

### Requirement: Custom presets in scene files
A scene file MAY define presets per custom target, each with an ID unique in the scene, an optional name and a payload. A file whose presets have a missing or repeated ID, no payload, or a target the scene has no custom instruction for SHALL be reported as invalid.

#### Scenario: Preset for an unknown target
- **WHEN** a scene file has presets for a target without a custom instruction in the base or any variant
- **THEN** the file is reported as invalid
