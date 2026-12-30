# Integrations

- [Integrations](#integrations)
  - [Shared settings](#shared-settings)
  - [Lights](#lights)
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

## Virtual lights

Pretend lights to try scenes without hardware. They log what they are told. No real light integration (Philips Hue, Home Assistant, Matter) exists yet.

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
