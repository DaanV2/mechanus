# Battle maps

A battle map is what a screen shows for the `battlemap` view: grid settings plus an ordered list of typed layers. It is a JSON file, `<name>.map.json`, in the scene's folder, written by hand or [imported](#importing-maps) from another map maker. See [scenes.md](../architecture/scenes.md#screens--views) for how this fits in the scene model.

A scene points to a map from a screen instruction:

```json
{ "view": "battlemap", "asset": "maps/tavern.map.json" }
```

The file extension makes it a map. Any other asset (`"asset": "maps/cave.webp"`) is shown as one image under a default grid of 70 pixel cells, sized by the image.

Map files are configuration: the server reads them when it instructs a screen and only sends what the screen may see. They are not served under `/assets/`, as they name where hidden entities are. A file is read every time a screen is instructed, so an edit shows the next time the scene is activated.

## Folder layout

```text
<app config dir>/
├── rooms/room.yaml                   The room: devices and target bindings, see scene-files.md
├── scenes/
│   ├── tavern.yaml                   The scene config, see scene-files.md
│   └── tavern/                       The scene's assets
│       ├── maps/tavern.map.json
│       ├── images/floor.webp
│       └── tokens/barkeep.png
└── shared/                           Assets shared between scenes
    └── props/barrel.png
```

Asset references are relative to the scene's folder (`images/floor.webp`) or point to the shared folder (`shared:/props/barrel.png`), including the references inside a map file.

## Importing maps

`mechanus maps import` converts a Universal VTT file (`.dd2vtt`, which Dungeondraft and other map makers can export) into a battle map and its image:

```bash
mechanus maps import cave.dd2vtt
```

This writes to the folder of a scene in the [app config folder](./config-file.md):

```text
scenes/cave/maps/cave.map.json    The battle map: the grid and one image layer
scenes/cave/images/cave.png       The image of the map (.png, .jpg or .webp)
```

The scene and the map are named after the file. A file name that can't be a scene ID is turned into one: `The Cave (v2).dd2vtt` goes to scene `The-Cave-v2`, and the command says so. Choose other names with flags:

| Flag          | Description                                                                                          |
| ------------- | ---------------------------------------------------------------------------------------------------- |
| `--scene`     | ID of the scene to add the map to. Letters, digits, `-` and `_`                                      |
| `--name`      | Name of the map and its files, by the [rules for asset names](./scene-files.md#assets), without `/` |
| `--force`     | Overwrite the map file and image when they exist                                                     |
| `--clean-all` | Remove everything in the folder of the scene before writing. Doesn't need `--force`                  |

```bash
mechanus maps import "The Cave.dd2vtt" --scene dungeon --name cave
```

### Importing again

When the map file or its image exists, the import fails and nothing changes. Pick another `--name`, or:

- `--force` overwrites those two files. Other files stay. **Changes you made in the map file, such as placed tokens, are lost.** An old image of another type (`cave.jpg` next to a new `cave.png`) stays behind.
- `--clean-all` **deletes everything in `scenes/<scene>/`**: all maps, images, tokens and videos, also the ones you added yourself. Check the scene ID first. The scene file (`scenes/<scene>.yaml`) and the `shared` folder are outside it and stay. If the scene's folder is a link, what it points to is emptied.

Nothing is overwritten or removed before the new map has been read and checked. `--clean-all` refuses to run when the file you're importing is in the folder it would empty.

- Run the command where you run the server, so both use the same app config folder: a `.config` folder in the working directory takes precedence. In Docker, put the file in your `config` folder and run `docker exec mechanus /app/mechanus maps import .config/cave.dd2vtt`.
- The scene config isn't created or changed. Point to the map from a screen instruction in the [scene file](./scene-files.md#scene-file): `{ view: battlemap, asset: maps/cave.map.json }`.
- A battle map holds only what is listed under [Format](#format). **Walls, doors and windows, lights and ambient light are left out**, and the command lists what it dropped. Light that is baked into the image stays visible.
- The image fills the map's size in squares. A map that ends in part of a square gets a whole grid cell there.
- Files up to 512 MiB are read, and the image must fit the upload limit `assets.max-upload-size-mb` (see the [settings](../../server/docs/settings.md)). A square can be up to 4096 pixels, and a map up to 10000 squares wide or high.

### Importing Dungeondraft maps

Dungeondraft's own map files (`.dungeondraft_map`) hold the drawing as shapes, and refer to Dungeondraft's built-in textures instead of containing an image. Import them in two steps:

```bash
mechanus maps import-assets
mechanus maps import tavern.dungeondraft_map
```

`import-assets` copies the textures from your installation of Dungeondraft (its `Dungeondraft.pck`) into the shared folder, as `shared/dungeondraft/<path of the texture>.png`. It looks in the usual places of your operating system; pass the folder Dungeondraft is installed in when it isn't found there: `mechanus maps import-assets "D:\Games\Dungeondraft"`. Run it once. **The textures belong to Dungeondraft**: they are copied for your own use, don't share or publish the `shared/dungeondraft` folder.

The import writes one battle map file, `scenes/tavern/maps/tavern.map.json`, without an image. It is built of [polygon](#polygon-layer-kind-polygon) layers (terrain and floors), [path](#path-layer-kind-path) layers (walls) and [instance groups](#entities-layer-kind-entities) (furniture, props and doors) that draw those shared textures. The flags are the same as for Universal VTT files. The grid is 256 pixels per cell, as in Dungeondraft.

- A texture that isn't in the shared folder (the textures weren't copied yet, or the map uses a custom asset pack) is drawn as a flat colour, or left out for props and doors. The map is still written, but the command **ends with an error** listing the missing textures. Run `import-assets`, then import the map again with `--force`.
- Roofs are drawn above everything, in the layer group `roofs` that starts hidden (see [Layer groups](#layer-groups)): the GM shows them from the scene controls. Set `"hidden": false` on the roof layers in the map file to start with them shown. A roof is drawn as a rectangle along its ridge, its texture is not rotated with it.
- Left out, and listed by the command: lights, texts, paths, cave drawings and tiles, shadows, building wear, the blending between terrain textures, levels other than the ground level, and the rotation and outline of floors.
- Dungeondraft's file format is not documented by its maker. Files of format version 3 are read, others are refused.

## Format

```json
{
  "version": 0,
  "name": "Tavern",
  "background_color": "#101010",
  "grid": { "cell_size": 70, "columns": 16, "rows": 9, "line_color": "#000000" },
  "layers": [
    { "id": "floor", "kind": "image", "asset": "images/floor.svg" },
    {
      "id": "rug",
      "kind": "image",
      "asset": "images/rug.svg",
      "position": { "x": 6, "y": 3 },
      "size": { "x": 4, "y": 3 }
    },
    {
      "id": "tokens",
      "kind": "entities",
      "instance_groups": [
        {
          "id": "barrels",
          "asset": "shared:/props/barrel.svg",
          "instances": [{ "x": 1, "y": 1 }, { "x": 2, "y": 1, "rotation": 45 }]
        }
      ],
      "entities": [
        { "entity": "barkeep", "asset": "tokens/barkeep.svg", "position": { "x": 11, "y": 2 } },
        { "entity": "hero", "position": { "x": 4, "y": 4 } }
      ]
    }
  ]
}
```

Unknown fields and invalid values are an error, so a typo doesn't silently do nothing: activating the scene reports it as a device error, and the screen keeps what it was showing.

### Map

| Field              | Required | Description                                                    |
| ------------------ | -------- | -------------------------------------------------------------- |
| `version`          |          | Format version, only `0` exists                                |
| `name`             |          | Display name                                                   |
| `background_color` |          | `#rrggbb` shown behind the layers and around the map           |
| `grid`             | yes      | See [Grid](#grid)                                              |
| `layers`           |          | Drawn in order, the first layer at the bottom                  |

### Layer groups

Every layer can have a `group`: a name (letters, digits, spaces, `-` and `_`, at most 64) that the GM shows or hides with all the other layers of that group, from the scene controls of the GM view. Use it for what covers the map, such as roofs or a secret room. A layer without a group is always drawn.

| Field    | Required | Description                                                                                                                  |
| -------- | -------- | ---------------------------------------------------------------------------------------------------------------------------- |
| `group`  |          | The group the layer is in                                                                                                    |
| `hidden` |          | `true` when the group starts hidden. Needs a `group`, and all layers of a group have to say the same                         |

The GM sees every group with whether it is drawn now. That is what the GM chose, and when nothing was chosen yet, how the map starts it. The choice is kept in the scene's state, so it survives a restart and goes away with a reset of the scene.

### Grid

Positions and sizes in a map are in grid units: 1 is one cell. One map pixel is one pixel of an image at its natural size. A screen scales the whole map to fit.

| Field                  | Required | Description                                                             |
| ---------------------- | -------- | ----------------------------------------------------------------------- |
| `cell_size`            | yes      | Size of one cell in map pixels                                          |
| `columns`, `rows`      | yes      | Size of the map in cells                                                |
| `x_offset`, `y_offset` |          | Moves the grid, entities and instances, in map pixels. Use it to line them up with a grid painted on an image. Image layers stay where they are |
| `hidden`               |          | `true` to not draw the grid lines                                       |
| `line_color`           |          | `#rrggbb` of the grid lines, black by default                           |

The grid lines are drawn above the image layers and below the first entities layer.

### Rooms

The map can name areas the GM reveals from the fog of war with one click:

```json
"rooms": [
  {
    "id": "cellar",
    "name": "Cellar",
    "points": [{ "x": 2, "y": 2 }, { "x": 6, "y": 2 }, { "x": 6, "y": 5 }, { "x": 2, "y": 5 }]
  }
]
```

| Field    | Required | Description                                                  |
| -------- | -------- | ------------------------------------------------------------ |
| `id`     | yes      | Unique within the map                                        |
| `name`   |          | Shown to the GM, the `id` when left out                      |
| `points` | yes      | 3 to 200 corners of a polygon, in grid units from the origin |

Only GMs receive the rooms.

## Fog of war

Open a screen that shows the battle map (`/views/devices/?device=<id>`) while logged in as a GM: the toolbar switches the fog on, after which the whole map is covered. **Reveal** and **Hide** work on a room of the map, or on a polygon you draw corner by corner (finish with the button, Enter, or a click on the first corner). **Cover all** fogs everything again. You see through the fog; the TV and players don't, and they aren't sent the tokens whose center is fogged, except those a player controls. The fog is the same for all variants of the scene and is kept until the scene is reset.

Fog covers what screens draw, not the files: the map's images are still loaded by every screen. A screen opened by a logged in GM sees through the fog, so show the table with a paired device.

### Image layer (`"kind": "image"`)

| Field      | Required | Description                                                           |
| ---------- | -------- | --------------------------------------------------------------------- |
| `id`       | yes      | Unique within the map                                                 |
| `asset`    | yes      | The image, or a video                                                 |
| `position` |          | Top left corner in grid units, from the map's top left. Default `0,0` |
| `size`     |          | Size in grid units. Default the image's natural size                  |
| `opacity`  |          | Between `0` and `1`. Default `1`                                      |

### Polygon layer (`"kind": "polygon"`)

Fills a polygon with a texture repeated over it, or with a flat colour. The texture is anchored to the map, so neighbouring polygons with the same texture line up.

| Field             | Required | Description                                                                                                         |
| ----------------- | -------- | ------------------------------------------------------------------------------------------------------------------- |
| `id`              | yes      | Unique within the map                                                                                               |
| `points`          | yes      | The corners, at least 3, each with `x` and `y` in grid units from the map's top left                                |
| `holes`           |          | Areas cut out of the polygon: a list of lists of at least 3 points                                                  |
| `asset`           | \*       | The texture, repeated                                                                                               |
| `color`           | \*       | `#rrggbb`: the fill without an `asset`, else a tint over the texture                                                |
| `texels_per_cell` |          | Texture pixels per grid cell: 256 draws a 256 pixel texture one cell wide. Default: one texture pixel per map pixel |
| `opacity`         |          | Between `0` and `1`. Default `1`                                                                                    |

\* An `asset` or a `color` is required.

### Path layer (`"kind": "path"`)

Draws a texture along a line, such as a wall. The texture is as wide as the line and repeats along its length.

| Field     | Required | Description                                                                |
| --------- | -------- | -------------------------------------------------------------------------- |
| `id`      | yes      | Unique within the map                                                      |
| `points`  | yes      | The points of the line, at least 2, in grid units from the map's top left  |
| `width`   | yes      | Thickness of the line in grid units                                        |
| `loop`    |          | `true` to connect the last point to the first                              |
| `asset`   | \*       | The texture                                                                |
| `color`   | \*       | `#rrggbb`: the colour of the line without an `asset`, else a tint          |
| `opacity` |          | Between `0` and `1`. Default `1`                                           |

\* An `asset` or a `color` is required.

### Entities layer (`"kind": "entities"`)

Holds `instance_groups` and, on top of them, `entities`. An `id` is required, unique within the map.

**`entities`** places the scene's entities (`entities` in the scene config) on the map. A placement draws nothing while its entity is hidden, removed or not in the scene: hidden entities are never sent to a screen. An entity can be placed once per map. Within a layer, tokens are drawn sorted by entity ID.

| Field      | Required | Description                                                  |
| ---------- | -------- | ------------------------------------------------------------ |
| `entity`   | yes      | ID of the entity in the scene                                |
| `asset`    |          | Token image. Default a coloured disc with the name's initial |
| `position` | yes      | Top left corner in grid units                                |
| `size`     |          | Size in grid units. Default one cell                         |
| `rotation` |          | Degrees around the center                                    |

The position is where the entity starts. Moving tokens during play is not built yet; those positions will be stored in the scene's state, not in this file.

**`instance_groups`** draws one asset at many positions, for scenery such as trees, barrels and rubble. Instances have no identity in the scene. A group's instances are drawn together in one go, so a map can hold thousands of them.

| Field       | Required | Description                                                         |
| ----------- | -------- | ------------------------------------------------------------------- |
| `id`        | yes      | Unique within the layer                                             |
| `asset`     | yes      | Image of every instance                                             |
| `size`      |          | Size of every instance in grid units. Default one cell              |
| `instances` |          | Each with `x`, `y` (top left, in grid units) and optional `rotation`, `scale` (`x` and `y`, around the center), `mirror` (flip horizontally) and `color` (`#rrggbb` tint) |

## Example scene

[`docs/examples/battlemap`](../examples/battlemap) is a small scene to develop against: a tavern with image layers, barrels as an instance group, an NPC with a token, a player with a placeholder token, a hidden enemy, and a `night` variant with another map. It comes with a room binding the `table` target to the devices `example-tv` and `players`, a screen players may open to move the tokens they control.

`docker compose watch` copies it into the server each time the container starts, so after editing it run `docker compose restart mechanus`; uploads and other changes made there are lost when the container is rebuilt. Running the server yourself, copy the folders into a `.config` folder in the directory you start the server from, which then becomes the app config folder (or into your [app config folder](./config-file.md)):

```bash
cp -r docs/examples/battlemap/. server/.config/
```

```bash
just server start-server
```

Then:

1. Log in as a GM or admin, and open the TV view at `/views/devices/?device=example-tv`. Looking at a device's screen takes a logged in user. A screen without credentials goes to the pairing page instead.
2. In another tab, open the GM view at `/views/game-master/`.
3. Select a campaign (create one under **Campaigns** first when there is none), activate **Example tavern**, and switch to **Night**.

To use a real screen, [set it up and pair it](../getting-started/screen.md) and bind it to the `table` target.

## Pinging and measuring

On the screen view (`/views/devices/`) logged in users, and paired screens with a touch screen, have a **Ping** and a **Ruler** tool. Holding a finger or the mouse button still also pings. A ping shows on every screen showing the same map. The ruler is only for yourself unless **Show others** is on.

The ruler counts between grid squares, as the campaign says (**Campaigns** → the campaign → **Edit campaign**): every diagonal as one square (the default), diagonals as 1, 2, 1, 2, or the straight line, with 5 ft squares unless set otherwise.

## Looking around

On your own device (logged in) panning and zooming only changes what you see. You follow the table until you do, and **Follow table** takes you back. A new map does too. A GM can turn on **Move the table** to frame what everybody sees; it is off each time the page is opened. A paired touch screen moves the table itself.
