# Spec Delta

## MODIFIED Requirements

### Requirement: Admin user list
The system SHALL let admins list all user accounts on the `/users` page. GMs SHALL be able to list the names of all accounts, without their roles.

#### Scenario: Admin opens users
- **WHEN** an admin opens `/users`
- **THEN** every account is listed with its roles

#### Scenario: GM lists accounts
- **WHEN** a GM who is not an admin requests the user list
- **THEN** every account is returned without its roles

#### Scenario: Non-admin is refused
- **WHEN** a user without the gm role requests the user list
- **THEN** the system responds `PermissionDenied`
