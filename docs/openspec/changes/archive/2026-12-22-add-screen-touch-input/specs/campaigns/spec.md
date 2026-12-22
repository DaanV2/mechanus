# Spec Delta

## ADDED Requirements

### Requirement: Distance setting
The system SHALL keep per campaign how rulers count diagonals (every diagonal one square, the default; alternating 1 and 2; or the straight line) and the size of a grid square (5 ft by default), editable by whoever may manage the campaign.

#### Scenario: Change while playing
- **WHEN** the rule of the campaign being played is changed
- **THEN** the screens count with the new rule without activating the scene again

#### Scenario: Update without the setting
- **WHEN** a campaign is updated without a distance setting
- **THEN** its distance setting stays as it was
