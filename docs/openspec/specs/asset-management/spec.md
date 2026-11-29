# asset-management Specification

## Purpose

Lets the GM upload, list and remove the image, video and token assets that scenes and battle maps use.

## Requirements

### Requirement: Upload assets
The system SHALL let the GM upload files into the folder of a configured scene or the shared folder, optionally in a sub folder. An upload SHALL NOT replace an existing file, SHALL be refused when the file is empty or larger than the configured size limit, and SHALL leave no partial file behind when it fails.

#### Scenario: Upload a map image
- **WHEN** the GM uploads `cave.webp` to the `maps` folder of the `cave` scene
- **THEN** it is available as `maps/cave.webp` to that scene

#### Scenario: Upload a shared asset
- **WHEN** the GM uploads `barrel.png` to the `props` folder of the shared assets
- **THEN** every scene can use it as `shared:/props/barrel.png`

#### Scenario: Name in use
- **WHEN** the GM uploads a file to a path that already has a file
- **THEN** the upload is refused and the existing file is unchanged

#### Scenario: File too large
- **WHEN** the GM uploads a file larger than the size limit
- **THEN** the upload is refused and nothing is stored

#### Scenario: Unknown scene
- **WHEN** an upload names a scene that is not configured
- **THEN** it is refused

### Requirement: Manage assets
The system SHALL let the GM list, rename and delete the assets of a scene and the shared assets. A rename SHALL move an asset within the same scene folder or within the shared folder, and SHALL NOT replace an existing file. Neither a rename nor a delete changes the scene or battle map files that refer to the asset.

#### Scenario: List assets
- **WHEN** the GM lists the assets of a scene
- **THEN** each image and video in its folder is shown with the reference scene configuration uses for it and the URL it is served from

#### Scenario: Rename an asset
- **WHEN** the GM renames `maps/cave.webp` to `maps/grotto.webp`
- **THEN** it is listed and served under the new path only

#### Scenario: Delete an asset
- **WHEN** the GM deletes an unused shared asset
- **THEN** it is no longer listed or served

### Requirement: Only images and videos are managed
The system SHALL only upload, list, rename and delete image files (`avif`, `gif`, `jpg`, `jpeg`, `png`, `svg`, `webp`) and video files (`mp4`, `webm`), recognised by their extension. Other files in the asset folders, such as battle map files, SHALL be left alone.

#### Scenario: Web page
- **WHEN** a user uploads `page.html`
- **THEN** the upload is refused

#### Scenario: Battle map file
- **WHEN** a user tries to rename a battle map file to an image name
- **THEN** the rename is refused and the map file is still not served

### Requirement: Asset paths stay inside their folder
The system SHALL refuse a scene ID or asset path that could reach a file outside the chosen asset folder, including parent folder references, absolute paths, either kind of path separator trick and links that leave the folder. It SHALL also refuse hidden names and names that are not valid on every supported operating system.

#### Scenario: Path traversal
- **WHEN** a request names `../rooms/room.png` or `..\..\rooms\room.png` as the path of an asset
- **THEN** it is refused and no file is read, written or removed

### Requirement: Only users manage assets
The system SHALL require a logged in user with at least the `user` role to list, upload, rename and delete assets. Paired devices SHALL NOT be allowed to, and an upload SHALL NOT be authenticated by a cookie alone.

#### Scenario: Paired device
- **WHEN** a paired device tries to upload a file
- **THEN** it is refused

### Requirement: Assets are served safely
Managed assets SHALL be served through the content hashed asset URLs, with the media type of their extension, and in a way that does not let a file run scripts when it is opened on its own.

#### Scenario: Scripted image
- **WHEN** a browser opens an SVG asset that contains a script
- **THEN** the script does not run
