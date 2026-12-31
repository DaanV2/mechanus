# Documentation

Published at <https://daanv2.github.io/mechanus/>, built by [`site/`](./site) from the Markdown here. The sections below match the site's.

## Get started

- [Install](./getting-started/README.md): [Docker image](./getting-started/docker.md) or [run the app directly](./getting-started/binaries.md)
- [Log in and connect](./getting-started/connect.md)
- [Set up a screen](./getting-started/screen.md) and [keep it awake](./getting-started/screen-sleep.md)

## Guides

- [Battle maps](./configuration/battle-maps.md)
- [Scene and room files](./configuration/scene-files.md)
- [Content packs](./configuration/content-packs.md): drop-in folders with scenes and assets
- [Tokens](./configuration/tokens.md): how entities look on battle maps
- [Campaign journal](./journal.md): entries, notes and who sees them
- [Integrations](./configuration/integrations.md): [Philips Hue](./configuration/integrations/philips-hue.md), [virtual lights](./configuration/integrations/virtual-lights.md), [MQTT](./configuration/integrations/mqtt.md)
- [Database](./configuration/database.md)

## Tools

- [Config builder](https://daanv2.github.io/mechanus/tools/config-builder/)

## Reference

- [Config file](./configuration/config-file.md): where it is looked for, what is stored where
- [Settings](https://daanv2.github.io/mechanus/reference/settings/), generated from the server
- [OpenTelemetry](./configuration/opentelemetry.md)
- [Web server API](./api/webserver.md)
- [Screen WebSocket](./api/websocket.md)
- [Event API](./api/events.md)

## Concepts

- [Scenes and outputs](./architecture/scenes.md)
- [LAN discovery (mDNS)](./architecture/mdns.md)

## Developer

- [Architecture](./architecture/README.md): layers, server, client, protocols
- [Scene service and drivers](./architecture/scene-service.md)
- [Development](./development.md)
- [Contributing](./contributing.md)

Not on the site:

- [OpenSpec](./openspec/README.md): specs of current behaviour, changes still to build, and the milestones
- [server/docs](../server/docs/README.md): supplementary backend reference
- [client/docs](../client/docs/development.md): frontend dev commands
