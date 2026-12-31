# Design

## Context

Secret storage exists after `add-secret-storage`. Drivers were only built at startup, from the `integrations.*` config sets.

## Decisions

- **Providers**: Philips Hue and MQTT, the integrations that have settings
- **Access**: the operator role and up
- **Server configuration wins**, per provider: when any of its address or secret settings is given by flag, environment variable or `config.yaml`, the page shows it read only. Mixing the two could send a saved secret to an address it was not entered for
- **Stored values are write only**. An empty secret on save keeps the stored one, only while the address (and MQTT username) stay the same
- **One secret entry per provider**, holding its address and secret together, so they cannot get out of step
- **Applies at once**: each provider has one driver that stays registered and forwards to the connection of the current settings. Replacing closes the old connection before opening the new one, as two MQTT connections with one client ID push each other off. That is why a save holds the lock of its integration while the old connection closes, an exception to not holding a lock over the network: only changes to that integration wait
- **Discovery**: the LAN first (mDNS), `discovery.meethue.com` only when that finds nothing. The search asks from a port of its own, so bridges answer it directly: an mDNS library listening on port 5353, as openhue-go uses, got no answers on Windows. It lists the bridges behind the same public IPv4 address
- **Pairing**: one attempt per request, the page repeats it for 30 seconds. The server never holds a request open while waiting for the button

## Open Questions

None.
