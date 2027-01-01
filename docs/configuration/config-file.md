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

Besides config, Mechanus keeps state (the SQLite database and the [secrets key](#secrets)) in a state folder:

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
- **Audit logs** are files in the user data folder, see [audit logs](#audit-logs).

The state folder holds the default SQLite file and `secrets.key`. With PostgreSQL or MySQL only the key is left in it, keep it all the same: the database can't be read without it.

## Audit logs

Who did what in a campaign is written to `campaigns/<campaign id>/logs/<start time>.log` in the user data folder (Linux: `~/.local/share/mechanus`, macOS: `~/Library/Application Support/mechanus`, Windows: `%APPDATA%\mechanus`, or `.user` in the working directory). The app has no page for them: whoever can read that folder can read the logs. In a container, mount a volume on it to keep them.

A new file is started when one reaches 10 MB. Nothing is removed, also not when the campaign is deleted.

Every line is one entry as JSON:

```json
{"time":"2027-01-01T20:15:04Z","actor":{"id":"4f1c...","name":"anna"},"action":"scene.activated","id":"cave"}
```

| Field | Holds |
| --- | --- |
| `time` | When it happened, UTC |
| `actor` | Who did it: a user, or an API token (name only) |
| `action` | What was done, see below |
| `id`, `name` | What it was done to |
| `variant` | The variant of the scene, for a scene change |
| `text` | The message of an API token |

| Actions | Recorded when |
| --- | --- |
| `campaign.play_started`, `campaign.play_stopped` | The campaign starts or stops being played |
| `scene.activated`, `scene.variant_changed` | The scene or variant changes |
| `message.received` | An API token sends a message while the campaign is played |
| `campaign.created`, `campaign.updated`, `campaign.deleted`, `campaign.member_added`, `campaign.member_removed` | The campaign or its players change |
| `character.created`, `character.renamed`, `character.token_changed`, `character.deleted` | A character changes |
| `journal_entry.created`, `journal_entry.updated`, `journal_entry.hidden`, `journal_entry.unhidden`, `journal_entry.deleted` | A journal entry changes. Its text is not logged, and notes are not recorded |

## Secrets

The secrets the server has to store, such as the keys that sign logins, are encrypted in the database. There is nothing to set up: on the first start the server creates `secrets.key` in the state folder.

The key is taken from the first of:

| Setting | Environment variable | Holds |
| --- | --- | --- |
| `secrets.key` | `SECRETS_KEY` | The key itself |
| `secrets.key-file` | `SECRETS_KEY_FILE` | A file with the key, for example a Docker secret. The file has to exist |
| | | `secrets.key` in the state folder, created when missing |

A key is 32 random bytes in base64. To make one yourself:

```bash
openssl rand -base64 32
```

```powershell
[Convert]::ToBase64String([Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
```

Set it in the environment or in a key file rather than with `--secrets.key`, which shows in the process list. `mechanus config save` and the config file written on a first start leave the key out.

### What it protects

A copy of the database alone, such as a PostgreSQL or MySQL dump, doesn't give away the secrets. It doesn't protect against someone on the machine the server runs on, or with both the database and the key:

- A backup of the whole state folder holds the SQLite database **and** `secrets.key`. Keep the key elsewhere with `SECRETS_KEY` or `SECRETS_KEY_FILE` if such backups leave your hands.
- Linux and macOS let only the server's user read the created key file. On Windows the file gets the permissions of its folder: in the OS folder that is your account, but in a folder such as `C:\mechanus` other users of the machine may be able to read it.

### Turn encryption off

With `secrets.encryption: false` (`SECRETS_ENCRYPTION=false`) new secrets are stored as plain text and no key is created. Secrets that are encrypted already stay so until they are written again, so the server still needs their key. Turning encryption back on encrypts the plain ones at the next start.

### Upgrading

Secrets stored by an earlier version are encrypted at the first start, logins stay valid. An earlier version can't read them: before going back, run the [reset](#lost-key), after which everyone logs in again, screens are paired again and API tokens are created again.

### Lost key

The server doesn't start when the database holds encrypted secrets and it has no key, or another key than the one they were encrypted with. It changes nothing, so putting the right key back is enough.

If the key is gone, stop the server and delete the encrypted secrets. Run the command with the same database settings as the server, and from the same folder:

```bash
mechanus secrets reset        # asks before deleting, --yes skips that
```

The next start creates a new key. Everyone has to log in again, paired screens and integrations have to be paired again, and [API tokens](../api/events.md) have to be created again.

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
