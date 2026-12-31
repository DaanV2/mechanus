# Integrations

- [Integrations](#integrations)
  - [Shared settings](#shared-settings)
  - [Lights](#lights)
  - [Philips Hue](#philips-hue)
  - [Virtual lights](#virtual-lights)
  - [MQTT](#mqtt)
    - [Example](#example)
    - [What a device receives](#what-a-device-receives)

Integrations connect a scene to devices other than screens. They are configured via CLI flags, environment variables, or the [config file](./config-file.md), under `integrations`. How they work is described in [architecture/scene-service.md](../architecture/scene-service.md#driver-framework).

An integration without its settings is disabled. A room that uses a device of a disabled integration still works, the device is reported as failed each time a scene instructs it.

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

## Philips Hue

Drives the lights of one Philips Hue bridge (the square one, with current firmware), integration `hue`. It talks to the bridge on your network, no Hue account or internet is needed.

| Flag                         | Env var                    | Default | Description                                                          |
| ---------------------------- | -------------------------- | ------- | -------------------------------------------------------------------- |
| `--integrations.hue.bridge`  | `INTEGRATIONS_HUE_BRIDGE`  |         | IP address or host name of the bridge, without `https://`            |
| `--integrations.hue.app-key` | `INTEGRATIONS_HUE_APP_KEY` |         | Application key of the bridge. Prefer the environment variable over the config file |

Both are needed, the integration is disabled without them.

### Getting an application key

Find the address of the bridge in the Hue app (Settings, Bridges, then the info button). Press the button on top of the bridge, and within 30 seconds run one of:

```powershell
Invoke-RestMethod -SkipCertificateCheck -Method Post -Uri "https://192.168.1.20/api" -Body '{"devicetype":"mechanus#server"}'
```

```bash
curl -k -X POST https://192.168.1.20/api -d '{"devicetype":"mechanus#server"}'
```

The `username` in the answer is the application key.

### Naming a light

`light` is the ID of a light, a room, a zone or an entertainment area. The server logs every one it finds, with its kind and name (`found hue light`), when it connects and when they change.

```yaml
devices:
  table: { id: table, kind: light, integration: hue, config: { light: 3b7a1c2e-0d4f-4a57-9c1e-2f6b8d9e0a11 } }
```

- **Rooms and zones** are told in one command, so their lights change together. They can do what any of their lights can; a light ignores what it cannot do, so a white light in a room with colour lights keeps its white when a colour is set. They have no effects.
- **Entertainment areas** are told light by light, each gets what it can do, effects included. Streaming to an area is not supported.

The server sends the bridge at most 20 commands per second for single lights and 20 per second for rooms and zones, and waits when it has to. An older bridge may drop commands at that pace; a room or zone, which is one command, helps there.

A scene change has `integrations.apply-timeout` (5 seconds) per device, which is room for about 100 commands of each. Raise it when you have more.

A light that is off at the wall does not fail a command, its status shows it as unreachable.

A light that is off at the wall does not fail a command, its status shows it as unreachable.

The server starts even if the bridge is down, and keeps trying. It only trusts a bridge whose certificate is signed by Philips Hue.

## Virtual lights

Pretend lights to try scenes without hardware. They log what they are told. Home Assistant and Matter are not supported yet.

| Flag                            | Env var                       | Default | Description                            |
| ------------------------------- | ----------------------------- | ------- | -------------------------------------- |
| `--integrations.virtual.lights` | `INTEGRATIONS_VIRTUAL_LIGHTS` | `false` | Adds the lights below, integration `virtual` |

| `light`    | Can do                                                  |
| ---------- | ------------------------------------------------------- |
| `color`    | brightness, colour, colour temperature, fade, effects (`candle`, `fire`) |
| `white`    | brightness, colour temperature, fade                    |
| `dimmable` | brightness, fade                                        |
| `switch`   | on and off                                              |

## MQTT

Drives custom devices, such as fog machines, rumble packs and Arduino props, through an MQTT broker you run yourself. The topics, payloads and reconnect behaviour are described in [architecture/communication/mqtt.md](../architecture/communication/mqtt.md).

| Flag                           | Env var                      | Default    | Description                                                                                                                 |
| ------------------------------ | ---------------------------- | ---------- | --------------------------------------------------------------------------------------------------------------------------- |
| `--integrations.mqtt.broker`   | `INTEGRATIONS_MQTT_BROKER`   |            | Broker address (`tcp://`, `mqtt://`, `tls://`, `ssl://`, `mqtts://`, `ws://`, `wss://`). Empty disables the integration |
| `--integrations.mqtt.client-id` | `INTEGRATIONS_MQTT_CLIENT_ID` | `mechanus` | Client ID on the broker, has to be unique per broker                                                                        |
| `--integrations.mqtt.username` | `INTEGRATIONS_MQTT_USERNAME` |            | Username for the broker                                                                                                     |
| `--integrations.mqtt.password` | `INTEGRATIONS_MQTT_PASSWORD` |            | Password for the broker. Prefer the environment variable over the config file                                               |

The server starts even if the broker is down, and keeps trying to connect. An invalid broker address stops the server from starting.

### Example

`config.yaml`:

```yaml
integrations:
  apply-timeout: 5s
  mqtt:
    broker: tcp://192.168.1.10:1883
    username: mechanus
```

```bash
INTEGRATIONS_MQTT_PASSWORD=change-me
```

`rooms/room.yaml` binds a target to the device (see [scene-files.md](./scene-files.md) for the file format). `topic` is optional and defaults to `mechanus/devices/<device-id>/set`:

```yaml
version: 1
name: Living room
devices:
  fog-machine:
    id: fog-machine
    name: Fog machine
    kind: custom
    integration: mqtt
    config: { topic: props/fog-machine/set }
bindings:
  fog: [fog-machine]
```

`scenes/crypt.yaml` holds what that target should do. The payload can be any JSON / YAML value:

```yaml
version: 1
name: Crypt
instructions:
  custom:
    fog:
      payload: { burst_seconds: 3, fan: low }
```

### What a device receives

Activating the `crypt` scene publishes this, retained, to `props/fog-machine/set`:

```json
{
  "scene": "crypt",
  "variant": "",
  "target": "fog",
  "payload": { "burst_seconds": 3, "fan": "low" }
}
```

`variant` is empty for the scene's base instructions. Because the message is retained, a device receives the current instruction again when it reconnects, so make sure acting on it twice is harmless.

Devices and other software can also subscribe to:

| Topic                   | Retained | Content                                                                                                                 |
| ----------------------- | -------- | ----------------------------------------------------------------------------------------------------------------------- |
| `mechanus/events/scene` | no       | `{"scene": "crypt", "variant": "", "from": {"scene": "road", "variant": ""}}` on a scene or variant switch |
| `mechanus/status`       | yes      | `online` or `offline`. The broker publishes `offline` itself if the server disappears                                   |
