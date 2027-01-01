# event-api Specification

## Purpose

Lets third-party software follow what happens in the game, change the scene and send messages to the GM over a
WebSocket, authenticated with scoped API tokens.

## Requirements

### Requirement: API tokens
The system SHALL let admins, and only admins, create, list and revoke scoped API tokens for the event API. A token SHALL
expire, at most 2 years after it was created, and SHALL be shown only when it is created.

#### Scenario: Revoked token
- **WHEN** an admin revokes an API token
- **THEN** connections using it are closed and new ones refused

#### Scenario: Expiry too far away
- **WHEN** an admin creates a token that expires more than 2 years from now, or without an expiry
- **THEN** the request is refused

#### Scenario: Not a user token
- **WHEN** an API token is used on anything else than the event API
- **THEN** it is refused, and a user or device token is refused by the event API

### Requirement: Receive events
The system SHALL send every event of the event bus, except the details of edits that are only for the audit log, as JSON to connected clients whose token holds `<resource>:events` for
its resource, or `*:events`. A scene change SHALL carry the same data as the MQTT scene event, other events only IDs.

#### Scenario: Variant switch
- **WHEN** the GM switches variant
- **THEN** clients with `scenes:events` receive the scene event

#### Scenario: Resource without a scope
- **WHEN** a journal entry changes
- **THEN** a client holding only `scenes:events` receives nothing

#### Scenario: Slow client
- **WHEN** a client doesn't read its events
- **THEN** it is disconnected and the game is not held up

### Requirement: Change the scene
The system SHALL let a token with `scenes:execute` activate a scene, switch variant, adjust and clear an adjustment, and
SHALL reject those from other tokens.

#### Scenario: Missing scope
- **WHEN** a token without `scenes:execute` asks to activate a scene
- **THEN** it is rejected and the scene stays as it was

### Requirement: Messages to the GM
The system SHALL accept a text message from a token with `messages:execute`, show it to GMs with the name of the token,
and send it to clients with `messages:events`. Messages are kept until the server stops.

#### Scenario: Prop sends a message
- **WHEN** a token with `messages:execute` sends "the chest was opened"
- **THEN** the game master page shows a popup and lists the message
