# MQTT

MQTT is how Mechanus reaches custom devices — fog machines, rumble packs, Arduino props — and how other software on the network can follow what the scene is doing. The server is an MQTT **client**: it connects to a broker you run yourself (Mosquitto, EMQX, ...) and only publishes. It does not subscribe to anything, so a device cannot send anything back over MQTT yet.

Setup (broker address, credentials, room and scene files) is in [configuration/integrations/mqtt.md](../../configuration/integrations/mqtt.md). This page describes the protocol and how the driver behaves. The driver is `infrastructure/outputs/mqtt`; how drivers fit into scenes is in [scenes.md](../scene-service.md#driver-framework).

## Topics

Everything is published with QoS 1.

| Topic | Retained | Content |
| --- | --- | --- |
| `mechanus/devices/<device-id>/set` | yes | An [instruction envelope](#instruction-envelope) for one device. The `topic` key of the device's `config` in `rooms/room.yaml` replaces the default topic |
| `mechanus/events/scene` | no | A [scene event](#scene-events) on every scene or variant change |
| `mechanus/status` | yes | `online` or `offline` |

A device topic may not contain the wildcards `+` or `#`; such a device is reported as failed.

### Instruction envelope

When a scene (or variant) instructs a target that is bound to an MQTT device, the scene's `custom` payload for that target is wrapped and published to the device's topic:

```json
{
  "scene": "crypt",
  "variant": "",
  "target": "fog",
  "payload": { "burst_seconds": 3, "fan": "low" }
}
```

| Field | Content |
| --- | --- |
| `scene` | ID of the active scene |
| `variant` | ID of the active variant, empty for the scene's base instructions |
| `target` | The logical target the device is bound to (`fog`), so one device can serve several targets |
| `payload` | The scene's payload for that target, passed through untouched. Any JSON value |

Only `custom` instructions are published; screen, light and music instructions for the same target are ignored by this driver.

The message is **retained**: a device that (re)connects to the broker receives the current instruction straight away. Acting on the same instruction twice has to be harmless.

### Scene events

Published to `mechanus/events/scene` each time the active scene or variant changes, for devices and software that want to follow the game without being bound to a target:

```json
{ "scene": "crypt", "variant": "", "from": { "scene": "road", "variant": "" } }
```

`from` is left out for the first scene after the server started. Events describe the moment they happen, so they are not retained and are not kept for later when the broker is down.

### Availability

`mechanus/status` is `online` once the server is connected and `offline` after it left. The broker publishes `offline` itself (the MQTT *last will*) when the connection drops without a goodbye, and the server publishes it on a clean shutdown, so subscribers can always trust the retained value.

## Connection behaviour

- **Start up**: the server connects in the background. A broker that is not up yet never holds up the server; an invalid broker address does stop it from starting (a wrong address is a config mistake, a down broker is not).
- **Reconnect**: after a lost connection or a failed attempt the driver retries by itself, every 5 seconds at first and backing off to 30 seconds.
- **While the broker is down**: instructions fail right away and the device shows an error in the GM view's device table (`not connected`, with the reason of the last attempt). The driver keeps the **latest undelivered instruction per topic** and publishes it when the connection is back; older ones for the same topic are dropped, a device only needs the state it should be in now.
- **Timeouts**: a publish waits at most 5 seconds for the broker's acknowledgement; a connection attempt waits at most 5 seconds for the broker to answer.
- **Device status**: the status of an MQTT device is *online* when the connection is open and nothing waits to be delivered for its topic, see [scenes.md](../scene-service.md#driver-framework).

The retained message of a target that a later scene no longer instructs stays on the broker, as handling released targets is not built (see [scenes.md](../scenes.md)).

## Trying it

Watch everything the server publishes with any MQTT client, for example Mosquitto's:

```bash
mosquitto_sub -h 192.168.1.10 -t 'mechanus/#' -v
```

and look at the retained instruction a device would find:

```bash
mosquitto_sub -h 192.168.1.10 -t 'props/fog-machine/set' -C 1
```

## Logs and traces

The driver logs a connect, a lost connection and a failed connection attempt (once per reason), and warns about a publish that failed. Spans: `mqtt.Connected` and `mqtt.PublishSceneEvent`, see [OpenTelemetry](../../configuration/opentelemetry.md).
