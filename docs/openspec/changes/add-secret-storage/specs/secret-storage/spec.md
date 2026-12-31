# Spec Delta

## Purpose

Keeps the secrets the server has to store, such as signing keys and integration tokens, unreadable to someone who only has a copy of the database.

## ADDED Requirements

### Requirement: Stored secrets are encrypted by default
The system SHALL encrypt the keys that sign logins and every secret kept in secret storage, such as integration keys and tokens, unless encryption is turned off.

#### Scenario: A secret is stored
- **WHEN** the server stores a secret
- **THEN** the database does not contain the secret in readable form

#### Scenario: A secret is moved to another entry
- **WHEN** the encrypted value of one secret is copied over another in the database
- **THEN** the server does not accept it as that other secret

### Requirement: The encryption key can be supplied
The system SHALL take the encryption key from `secrets.key` (`SECRETS_KEY`), else from the file named by `secrets.key-file` (`SECRETS_KEY_FILE`), else from the key file in its data folder.

#### Scenario: Key in the environment
- **WHEN** `SECRETS_KEY` is set and a key file also exists
- **THEN** the key from `SECRETS_KEY` is used

#### Scenario: Configured key file is missing
- **WHEN** `SECRETS_KEY_FILE` names a file that does not exist
- **THEN** the server does not start and no key is created

#### Scenario: Key is not usable
- **WHEN** the supplied key is not a base64 value of 32 bytes
- **THEN** the server does not start and the error does not contain the value

### Requirement: A key is created without setup
The system SHALL create a key file in its data folder when encryption is on, no key is supplied, none exists there and the database holds no encrypted secret.

#### Scenario: First start
- **WHEN** a new install starts with no secret settings
- **THEN** a key file is created, readable by its owner only where the operating system supports that, and secrets are stored encrypted

#### Scenario: The key file cannot be written
- **WHEN** a key has to be created and the data folder cannot be written
- **THEN** the server does not start and the error names `SECRETS_KEY` and `SECRETS_KEY_FILE`

#### Scenario: Next start
- **WHEN** the server starts again
- **THEN** the same key file is used

### Requirement: Unreadable secrets stop the server
The system SHALL refuse to start when the database holds an encrypted secret and the key that encrypted it is not available, and MUST NOT create a key or overwrite the secret.

#### Scenario: Key file lost
- **WHEN** the database holds encrypted secrets and no key can be found
- **THEN** the server does not start and says which settings supply the key and how to reset the secrets

#### Scenario: Another key
- **WHEN** the supplied key is not the one the secrets were encrypted with
- **THEN** the server does not start and the secrets are unchanged

### Requirement: Encryption can be turned off
The system SHALL store new secrets as plain text when `secrets.encryption` is false, and then needs no key unless encrypted secrets exist.

#### Scenario: Off on a new install
- **WHEN** a new install starts with encryption off
- **THEN** no key file is created and secrets are stored as plain text

#### Scenario: Turned off later
- **WHEN** encryption is turned off while encrypted secrets exist
- **THEN** the server still needs their key and reads them

### Requirement: Plain secrets are encrypted when encryption is on
The system SHALL encrypt secrets that are stored as plain text when it starts with encryption on, keeping their values.

#### Scenario: Upgrade of an existing install
- **WHEN** a server with plain signing keys in its database starts with encryption on
- **THEN** the keys are encrypted and existing logins stay valid

### Requirement: The key is not written to the config file
The system MUST NOT write an encryption key given by environment variable or flag into a config file. A key the file already holds stays.

#### Scenario: Config saved with the key in the environment
- **WHEN** `mechanus config save` runs, or a first start writes a config file, with `SECRETS_KEY` set
- **THEN** the file does not contain that key

#### Scenario: Config saved over a file that holds a key
- **WHEN** a config file with `secrets.key` is saved again
- **THEN** the file still holds that key

### Requirement: Secrets can be reset
The system SHALL offer a command that deletes the encrypted secrets, so that an install whose key is lost can start again.

#### Scenario: Reset after losing the key
- **WHEN** an admin runs the reset command and starts the server
- **THEN** it starts with a new key, users log in again, screens and integrations have to be paired again and API tokens created again

#### Scenario: Reset without confirmation
- **WHEN** the reset command is run without confirming
- **THEN** nothing is deleted
