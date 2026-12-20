# Spec Delta

## ADDED Requirements

### Requirement: Change token art
The system SHALL let the GM change the art of an entity's token during play, to another look of the token or to any image of the scene's or the shared assets, with an optional size on the grid. The choice SHALL be kept as scene state until it is changed or the scene is reset.

#### Scenario: A druid changes shape
- **WHEN** the GM switches the `druid` entity to the `bear` look of its token
- **THEN** battle map screens draw the bear, at the size of that look, where the druid stands, and the scene's files are unchanged

#### Scenario: An image that wasn't prepared
- **WHEN** the GM gives an entity an image from the shared assets without a size
- **THEN** it is drawn with that image at the size it already had

#### Scenario: Variant switch
- **WHEN** the GM switches to another variant while the druid is a bear
- **THEN** the druid is still a bear
