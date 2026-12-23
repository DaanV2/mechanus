# Spec Delta

## ADDED Requirements

### Requirement: WebSockets from other sites
The system SHALL refuse a WebSocket opened by a web page of another host than the server itself, and SHALL accept one of the same host on any port.

#### Scenario: Another site
- **WHEN** a page of another site opens a WebSocket to the server in the browser of a signed-in user
- **THEN** the connection is refused

#### Scenario: Client served by a development server
- **WHEN** the client is served from another port of the same host
- **THEN** its WebSockets are accepted
