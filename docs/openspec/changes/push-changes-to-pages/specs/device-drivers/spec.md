# Spec Delta

## MODIFIED Requirements

### Requirement: Device status for the GM
The system SHALL track a health / connection status per device and let the GM list it; screens SHALL be `online` while the device has its screen open. An open GM page SHALL follow the statuses without a reload.

#### Scenario: TV closes its screen
- **WHEN** a bound TV closes the device view
- **THEN** its status in the GM view's Devices table is no longer `online`

#### Scenario: Broker goes away
- **WHEN** the connection to the MQTT broker is lost while the GM page is open
- **THEN** the page shows its devices as offline within about 10 seconds
