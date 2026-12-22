# Spec Delta

## MODIFIED Requirements

### Requirement: Role hierarchy
The system SHALL order the user roles `viewer` < `user` < `gm` < `operator` < `admin`, and a user holding a role SHALL pass every check for that role and for the roles below it. Roles belong to the account and SHALL apply across all campaigns. The client SHALL follow the same order when it decides what to show. The `device` role of paired devices is outside this order and SHALL NOT be assignable to a user.

#### Scenario: Higher role passes a lower check
- **WHEN** a user with only the `operator` role calls an endpoint that requires the `gm` role
- **THEN** the request is allowed

#### Scenario: Lower role fails a higher check
- **WHEN** a user with only the `user` role calls an endpoint that requires the `gm` role
- **THEN** the system responds `PermissionDenied`

#### Scenario: Assigning the device role
- **WHEN** an admin grants a user the `device` role
- **THEN** the system rejects the request
