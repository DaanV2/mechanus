# Spec Delta

## ADDED Requirements

### Requirement: Secrets can be entered in the web app
The system SHALL let a permitted user set and remove the secret of an integration in the web app, and MUST NOT send a stored value back.

#### Scenario: A secret is set
- **WHEN** a permitted user saves a token
- **THEN** it is stored in secret storage and the page shows that it is set, not the value

#### Scenario: A player tries
- **WHEN** a player sets a secret
- **THEN** the system refuses it

### Requirement: Settings override stored secrets
The system SHALL use a secret given by flag, environment variable or `config.yaml` over the one stored from the web app.

#### Scenario: Both are set
- **WHEN** the environment variable and a stored value both exist
- **THEN** the environment variable is used and the page says so
