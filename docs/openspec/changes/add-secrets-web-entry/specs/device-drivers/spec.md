# Spec Delta

## MODIFIED Requirements

### Requirement: Integration configuration
The system SHALL read global integration settings (credentials, bridge or broker addresses) from a config set per integration, and device-specific settings from the device's room configuration. For Philips Hue and MQTT it SHALL use the settings saved in the web app when the server configuration gives none of their address or secret settings.

#### Scenario: Broker address
- **WHEN** `integrations.mqtt` sets a broker address
- **THEN** the MQTT driver connects to that broker

#### Scenario: Both are set
- **WHEN** the server configuration sets a Hue bridge and one was saved in the web app
- **THEN** the server configuration's is used, and the page shows the integration as read only

## ADDED Requirements

### Requirement: Integrations are set up in the web app
The system SHALL let users with the operator role save and remove the settings of Philips Hue and MQTT in the web app, and SHALL apply them without a restart.

#### Scenario: Broker saved
- **WHEN** an operator saves a broker address
- **THEN** the MQTT driver connects to that broker without a restart

#### Scenario: Removed
- **WHEN** an operator removes a saved integration
- **THEN** its devices are reported as not configured

#### Scenario: A game master tries
- **WHEN** a user without the operator role reads or changes the integrations
- **THEN** the system refuses it

#### Scenario: Another address
- **WHEN** an operator changes the address and leaves the secret empty
- **THEN** the system refuses it and the stored secret is not sent to the new address

### Requirement: Guided Philips Hue setup
The system SHALL list the Hue bridges it finds on the local network, or those `discovery.meethue.com` reports when it finds none there, and SHALL get and save an application key once the button of the chosen bridge is pressed.

#### Scenario: Button pressed
- **WHEN** an operator picks a bridge and presses its button
- **THEN** the integration is saved and connected, without the key being shown

#### Scenario: Button not pressed
- **WHEN** pairing is tried before the button is pressed
- **THEN** the page asks to press it and nothing is saved
