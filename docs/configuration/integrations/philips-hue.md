# Philips Hue

- [Philips Hue](#philips-hue)
  - [Getting an application key](#getting-an-application-key)
  - [Naming a light](#naming-a-light)

Drives the lights of one Philips Hue bridge (the square one, with current firmware), integration `hue`. It talks to the bridge on your network, no Hue account is needed.

The easiest way to set it up is the [Integrations page](../integrations.md#set-up-in-the-web-app):

1. Choose **Guided setup** and **Search for bridges**. The server searches your network. Only when that finds nothing, it asks `discovery.meethue.com` for the bridges seen on your internet connection, which needs internet.
2. Pick your bridge, or type its address.
3. Choose **Pair** and press the button on top of the bridge within 30 seconds.

With an application key you already have, choose **I have an application key** instead. The settings below do the same from the server configuration.

The search on your network uses multicast, which does not reach a server in a Docker container on a bridge network. Type the address there.

| Flag                         | Env var                    | Default | Description                                                          |
| ---------------------------- | -------------------------- | ------- | -------------------------------------------------------------------- |
| `--integrations.hue.bridge`  | `INTEGRATIONS_HUE_BRIDGE`  |         | IP address or host name of the bridge, without `https://`            |
| `--integrations.hue.app-key` | `INTEGRATIONS_HUE_APP_KEY` |         | Application key of the bridge. Prefer the environment variable over the config file |

Both are needed, the integration is disabled without them.

## Getting an application key

The guided setup does this for you. By hand:

Find the address of the bridge in the Hue app (Settings, Bridges, then the info button). Press the button on top of the bridge, and within 30 seconds run one of:

```powershell
Invoke-RestMethod -SkipCertificateCheck -Method Post -Uri "https://192.168.1.20/api" -Body '{"devicetype":"mechanus#server"}'
```

```bash
curl -k -X POST https://192.168.1.20/api -d '{"devicetype":"mechanus#server"}'
```

The `username` in the answer is the application key.

## Naming a light

A room device names it in its `light` setting, see [lights](../integrations.md#lights). `light` is the ID of a light, a room, a zone or an entertainment area. The server logs every one it finds, with its kind and name (`found hue light`), when it connects and when they change.

```yaml
devices:
  table: { id: table, kind: light, integration: hue, config: { light: 3b7a1c2e-0d4f-4a57-9c1e-2f6b8d9e0a11 } }
```

- **Rooms and zones** are told in one command, so their lights change together. They can do what any of their lights can; a light ignores what it cannot do, so a white light in a room with colour lights keeps its white when a colour is set. They have no effects.
- **Entertainment areas** are told light by light, each gets what it can do, effects included. Streaming to an area is not supported.

The server sends the bridge at most 20 commands per second for single lights and 20 per second for rooms and zones, and waits when it has to. An older bridge may drop commands at that pace; a room or zone, which is one command, helps there.

A scene change has [`integrations.apply-timeout`](../integrations.md#shared-settings) (5 seconds) per device, which is room for about 100 commands of each. Raise it when you have more.

A light that is off at the wall does not fail a command, its status shows it as unreachable.

The server starts even if the bridge is down, and keeps trying. It only trusts a bridge whose certificate is signed by Philips Hue.

Part of [Integrations](../integrations.md), which has the settings shared by all of them.
