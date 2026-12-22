# Spec Delta

## MODIFIED Requirements

### Requirement: Initial setup and ping
The system SHALL answer `InitialSetupRequest` on the screen WebSocket with the device's current screen state, and SHALL treat `Ping` as a ping on the battle map (see `battle-maps`).

#### Scenario: Screen connects during a scene
- **WHEN** a bound device connects while a scene is active and sends `InitialSetupRequest`
- **THEN** it receives the current screen state for its target
