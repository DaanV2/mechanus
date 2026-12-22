# config-schema Specification

## Purpose

Describes every server setting in a machine-readable form, so config files can be validated, completed in an editor and built with a form.

## Requirements

### Requirement: Settings schema command
The server binary SHALL provide `config schema`, which prints a JSON Schema of `config.yaml` with, for every setting, its type, default and description, plus its command-line flag and environment variable, generated from the same config sets the server reads.

#### Scenario: Print the schema
- **WHEN** a user runs `mechanus config schema`
- **THEN** a valid JSON Schema is printed to standard output and nothing is started

#### Scenario: New setting
- **WHEN** a flag is added to a config set
- **THEN** it appears in the schema output without any other change

#### Scenario: Example config is valid
- **WHEN** `docs/examples/config.yaml` is validated against the schema
- **THEN** it passes

### Requirement: Every setting is described
Each setting SHALL carry a description, and CI SHALL fail when one is missing.

#### Scenario: Undocumented flag
- **WHEN** a flag without a description is added
- **THEN** the schema check fails

### Requirement: Published schema
The docs site SHALL serve the schema at `schema.json` in its root, built from that commit's server code, so a config file can reference it with `$schema`. The schema SHALL accept an optional top-level `$schema` property and SHALL NOT reject unknown keys.

#### Scenario: Editor validation
- **WHEN** a user adds `# yaml-language-server: $schema=<site>/schema.json` to `config.yaml`
- **THEN** a YAML-aware editor offers completion and descriptions for known settings and flags wrong types

#### Scenario: Config with a `$schema` key
- **WHEN** the server loads a config file that contains a `$schema` key
- **THEN** it starts normally

#### Scenario: Schema in sync
- **WHEN** the site is deployed
- **THEN** `schema.json` is the output of `config schema` for the same commit

### Requirement: Config builder
The docs site SHALL offer a form built from the settings schema that produces a valid `config.yaml`, with live preview, copy, download and the config file locations per OS. The output SHALL start with the `$schema` modeline.

#### Scenario: Build a config
- **WHEN** a visitor changes a setting in the form
- **THEN** the YAML preview updates, and omits settings left at their default

#### Scenario: Schema in sync
- **WHEN** the site is built
- **THEN** the form uses the schema generated from that commit's server code
