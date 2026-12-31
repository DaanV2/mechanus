# Integrations

- [Integrations](#integrations)
  - [Set up in the web app](#set-up-in-the-web-app)
  - [Shared settings](#shared-settings)
  - [Lights](#lights)

Integrations connect a scene to devices other than screens. They are configured via CLI flags, environment variables, or the [config file](./config-file.md), under `integrations`. Philips Hue and MQTT can also be [set up in the web app](#set-up-in-the-web-app). How they work is described in [architecture/scene-service.md](../architecture/scene-service.md#driver-framework).

An integration without its settings is disabled. A room that uses a device of a disabled integration still works, the device is reported as failed each time a scene instructs it.

Each integration has its own page:

| Page                                              | `integration` | Drives                                                           |
| ------------------------------------------------- | ------------- | ---------------------------------------------------------------- |
| [Philips Hue](./integrations/philips-hue.md)      | `hue`         | Lights, rooms, zones and entertainment areas of one Hue bridge   |
| [Virtual lights](./integrations/virtual-lights.md) | `virtual`     | Pretend lights to try scenes without hardware                    |
| [MQTT](./integrations/mqtt.md)                    | `mqtt`        | Custom devices, through an MQTT broker                           |

## Set up in the web app

Operators and admins can set up Philips Hue and MQTT on the Integrations page, in the menu under your name. What you save there applies at once, without a restart.

- **Secrets** (the Hue application key, the MQTT password) are kept in secret storage, encrypted unless `secrets.encryption` is off, and are never shown again. Leave the field empty to keep the stored one; after changing the address or username you have to enter it again.
- **The server configuration wins.** When a flag, environment variable or `config.yaml` sets the address or a secret of an integration, the page shows it read only. To manage it on the page, remove those settings and restart the server.
- `mechanus secrets reset`, for a lost encryption key, also deletes what was saved here.

## Shared settings

| Flag                         | Env var                      | Default | Description                                                               |
| ---------------------------- | ---------------------------- | ------- | ------------------------------------------------------------------------- |
| `--integrations.apply-timeout` | `INTEGRATIONS_APPLY_TIMEOUT` | `5s`    | How long a device gets to process an instruction, `0` means no limit |

## Lights

A room device of kind `light` names its light in its `config`, in the `light` setting. What the light is called depends on the integration.

```yaml
devices:
  ceiling: { id: ceiling, kind: light, integration: virtual, config: { light: color } }
```

A light only gets what it can do: a scene's colour becomes a warm or cool white on a light that has colour temperature but no colour, and is left out on a light with neither.

The light integrations are [Philips Hue](./integrations/philips-hue.md) and [virtual lights](./integrations/virtual-lights.md). Home Assistant and Matter are not supported yet.
