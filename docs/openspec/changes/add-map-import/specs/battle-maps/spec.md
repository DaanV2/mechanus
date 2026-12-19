# Spec Delta

## ADDED Requirements

### Requirement: Polygon layers
The system SHALL support battle map layers of kind `polygon` that fill a polygon with a tiled texture or a flat colour.

#### Scenario: Tiled texture
- **WHEN** a map has a polygon layer with an asset, points and `texels_per_cell`
- **THEN** screens draw the texture repeated inside the polygon, `texels_per_cell` texture pixels to a grid cell, with the layer's tint and opacity

#### Scenario: Flat colour
- **WHEN** a polygon layer has a colour and no asset
- **THEN** screens fill the polygon with that colour

#### Scenario: Invalid polygon
- **WHEN** a polygon layer has fewer than 3 points, or neither an asset nor a colour
- **THEN** the map file is rejected with an error naming the layer

### Requirement: Path layers
The system SHALL support battle map layers of kind `path` that draw a texture along a line of points.

#### Scenario: Textured line
- **WHEN** a map has a path layer with an asset, points and a width
- **THEN** screens draw the texture along the line at that width, with the layer's tint
- **AND** the line is closed when the layer says it loops

#### Scenario: Invalid path
- **WHEN** a path layer has fewer than 2 points or no width
- **THEN** the map file is rejected with an error naming the layer

### Requirement: Layer groups
The system SHALL let layers of a battle map belong to a group that starts hidden or shown, and let the GM show or hide a group of the active scene.

#### Scenario: Group starts hidden
- **WHEN** a map has layers in a group with `hidden` set and the GM chose nothing for the group
- **THEN** screens don't draw those layers
- **AND** the GM sees the group as hidden

#### Scenario: GM shows a group
- **WHEN** the GM shows a group
- **THEN** every screen showing the map draws the layers of the group
- **AND** the choice is kept in the scene's state, and removed by a reset of the scene

#### Scenario: Invalid group
- **WHEN** a layer is hidden without a group, has an invalid group name, or its group starts hidden in one layer and shown in another
- **THEN** the map file is rejected with an error naming the layer

### Requirement: Instance appearance
The system SHALL let each instance of an instance group carry its own scale, mirroring and tint next to its rotation.

#### Scenario: Scaled and mirrored instance
- **WHEN** an instance has a scale and `mirror` set
- **THEN** screens draw it at that scale, flipped horizontally
