# screen-views Specification

## Purpose

Defines what a device screen shows: the full-screen device view driven entirely by the screen state the server pushes, and the view kinds it can render.

## Requirements

### Requirement: Device view
The client SHALL provide a full-screen device view at `/views/devices/` that renders whatever screen state the server sends, reconnects automatically, and accepts `?device=` / `?type=` overrides.

#### Scenario: TV opens the device view
- **WHEN** a paired TV opens `/views/devices/`
- **THEN** it connects with its device credentials and shows the view from its screen state

#### Scenario: Unpaired device
- **WHEN** a device without credentials opens the device view
- **THEN** it is sent to `/devices/pair`

### Requirement: Screen state replaces the screen
The system SHALL send a complete screen state (view, overlays, layers, entities, grid and camera) on initial setup and whenever a scene instruction changes, and the client SHALL replace what it shows with it.

#### Scenario: Variant switch
- **WHEN** a new screen state arrives for a device
- **THEN** the device shows the new state in full, with nothing left over from the old one

### Requirement: View kinds
The client SHALL render the `battlemap` (layers and grid), `scenery` (image or video), `splash` and `blank` views.

#### Scenario: Scenery video
- **WHEN** the screen state names the `scenery` view with a video asset
- **THEN** the device plays the video full screen

### Requirement: Entity overlay on all views
The system SHALL support an `entities` overlay on every view kind that shows the visible entities with their portrait, name, and the bars and conditions everyone may see.

#### Scenario: Overlay on a battle map
- **WHEN** a battle map instruction enables the `entities` overlay
- **THEN** the screen shows the visible entities and no hidden ones

#### Scenario: Scenery with entities
- **WHEN** a scenery instruction enables the `entities` overlay
- **THEN** portraits and names of visible entities are shown over the scenery

#### Scenario: Blank view with entities
- **WHEN** a screen connects while its blank view enables the `entities` overlay
- **THEN** the overlay is shown, not the splash screen

### Requirement: Content-hashed scene assets
The system SHALL serve scene assets under `/assets/scenes/<scene id>/...` and shared assets under `/assets/shared/...` with content-hashed URLs, and screen state SHALL reference assets by those URLs.

#### Scenario: Asset changed on disk
- **WHEN** an asset file's content changes
- **THEN** its URL in new screen states changes so screens do not show a cached old version

### Requirement: Info board view
The client SHALL render an `infoboard` view that lists the titles of the journal entries of the campaign being played that are not hidden, and shows the current handout's title, text and image. It SHALL NOT show notes or anything of a hidden entry.

#### Scenario: Entry revealed
- **WHEN** the GM unhides an entry while an info board is shown
- **THEN** the board lists it without a scene change

#### Scenario: Campaign switched
- **WHEN** the GM switches to a campaign whose resumed scene shows an info board
- **THEN** info boards show the journal of that campaign

### Requirement: Info board handout
The system SHALL show on info boards the entry the scene instruction names as handout, and SHALL let a GM show another entry or none during play. A hidden entry, or an entry of another campaign, SHALL NOT be shown.

#### Scenario: Handout from the scene
- **WHEN** a variant's info board instruction names a visible entry
- **THEN** the board shows that entry

#### Scenario: GM shows a handout
- **WHEN** the GM shows a visible entry on the info board
- **THEN** every info board of the active scene shows it

#### Scenario: Handout gets hidden
- **WHEN** the entry on the board is hidden
- **THEN** its title, text and image leave the board

### Requirement: Scrolling a handout
The system SHALL let a handout that does not fit on an info board be scrolled by a logged-in user, and on a paired touch screen whose touch mode is not `none` while touch screens are not locked. Each screen SHALL scroll on its own. Other screens SHALL cut the handout off.

#### Scenario: Read on a phone
- **WHEN** a player scrolls the handout on their own device
- **THEN** the other screens showing that info board do not move

#### Scenario: Locked
- **WHEN** the GM locks touch screens
- **THEN** a paired screen no longer scrolls and keeps its place

#### Scenario: TV without touch
- **WHEN** a paired screen without a touch screen shows a long handout
- **THEN** the text is cut off with an ellipsis
