# Spec Delta

## ADDED Requirements

### Requirement: A failed scene change changes nothing
The system SHALL leave the active scene, its variant and its state as they were when activating a scene, switching variant, resetting or another scene change is answered with an error. A device that can't be reached is not such an error: the change is made, and the devices that failed are named in the answer.

#### Scenario: Activating fails
- **WHEN** the GM activates the `road` scene while `cave` is active, and the server can't save or read what it needs
- **THEN** the GM gets an error, `cave` is still active, and is the scene that is resumed after a restart

#### Scenario: Trying a failed variant switch again
- **WHEN** switching to variant `night` failed, and the GM switches to it again
- **THEN** the devices are instructed and the scene event is published, as if it was the first try

#### Scenario: A device can't be reached
- **WHEN** the GM switches variant and a light bridge doesn't answer
- **THEN** the variant is switched, and the answer names the light that failed
