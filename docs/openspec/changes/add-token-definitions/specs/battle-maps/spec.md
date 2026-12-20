# Spec Delta

## MODIFIED Requirements

### Requirement: Entity tokens
The system SHALL draw entity tokens at the position from the map file, unless the scene state holds a moved position, which takes precedence. The art and size SHALL come from the entity's token; an entity without one is drawn as a placeholder.

#### Scenario: Token moved earlier
- **WHEN** a scene is re-activated after a token was moved
- **THEN** the token is drawn at its moved position

#### Scenario: Same entity on two maps
- **WHEN** two battle maps of a scene place the `druid` entity
- **THEN** both draw it with the art and size of its token
