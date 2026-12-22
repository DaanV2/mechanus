# Config file

Mechanus looks for a `config.yaml` in the folders below, in this order, and uses the first one it finds. Run `mechanus config paths` (or `go run main.go config paths`) to print the exact folders on your machine.

If a `.config` folder exists in the current working directory, it replaces the OS config folder in this list. The same goes for a `.user` folder, which replaces the OS user data folder.

## Linux

Follows the XDG Base Directory spec: `$XDG_CONFIG_HOME` defaults to `~/.config`, `$XDG_DATA_HOME` to `~/.local/share`.

- `.config/config.yaml`
- `~/.config/mechanus/.config/config.yaml`
- `~/.local/share/mechanus/.config/config.yaml`
- `~/.config/mechanus/config.yaml`
- `~/.local/share/mechanus/config.yaml`

## macOS

- `.config/config.yaml`
- `~/Library/Preferences/mechanus/.config/config.yaml`
- `~/Library/Application Support/mechanus/.config/config.yaml`
- `~/Library/Preferences/mechanus/config.yaml`
- `~/Library/Application Support/mechanus/config.yaml`

## Windows

Config and user data share the same folder, `%APPDATA%\mechanus` (falls back to `%USERPROFILE%\AppData\Roaming\mechanus`).

- `.\.config\config.yaml`
- `%APPDATA%\mechanus\.config\config.yaml`
- `%APPDATA%\mechanus\config.yaml`

## Other folders

Besides config, Mechanus keeps state (the SQLite database) in a state folder:

| OS      | State folder                                                       |
| ------- | ------------------------------------------------------------------ |
| Linux   | `$XDG_STATE_HOME/mechanus` (default `~/.local/state/mechanus`)     |
| macOS   | `~/Library/Application Support/mechanus/State`                     |
| Windows | `%LOCALAPPDATA%\mechanus`                                          |

A `.local` folder in the current working directory replaces it.

## What is stored where

The database holds users, campaigns, characters, invites, paired devices, issued token IDs and a key-value table. That key-value table stores the keys that sign the tokens and the runtime state of scenes (`scenes.State`, under keys prefixed `state/scene/`).

Not everything is in the database, and this isn't configurable:

- **Scene and room configuration** (`scenes/`, `rooms/`, `shared/`) are files in the config folder, see the folders above and [battle maps](./battle-maps.md).
- **What a screen shows** is only kept in memory: the server builds it from the active scene.

The state folder holds nothing but the default SQLite file, so with PostgreSQL or MySQL there is nothing in it to back up.

## Editor completion and validation

Mechanus publishes a [JSON Schema](https://json-schema.org/) of `config.yaml`, with the type, default and description of every setting. Reference it on the first line of your file and an editor with YAML language support offers completion, shows the description on hover and flags a value of the wrong type:

```yaml
# yaml-language-server: $schema=https://daanv2.github.io/mechanus/schema.json
server:
  port: 8080
```

The comment is all it takes in **VS Code** (with the Red Hat YAML extension), **JetBrains IDEs** and **Neovim** (with `yaml-language-server`). The server ignores the line, and also loads a file that has a `$schema:` key instead, which is how JSON-based tools expect to be pointed at a schema.

- The schema describes the latest release. A setting from an older release is not flagged as unknown, so an older config file still validates.
- Prefer a form? The [config builder](https://daanv2.github.io/mechanus/tools/config-builder/) writes a `config.yaml` with this line on top, and the [settings reference](https://daanv2.github.io/mechanus/reference/settings/) lists every setting with its flag and environment variable.
- `mechanus config schema` prints the schema of the version you run, to point an editor at a local copy.
