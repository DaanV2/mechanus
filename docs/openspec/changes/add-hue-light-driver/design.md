# Design

## Context

The provider interface, capabilities and shared driver exist, see [light providers](../../../architecture/scene-service.md#light-providers). The facts below come from openhue-go and third-party descriptions of the CLIP v2 API, not from Signify's documentation: they are not yet checked against a bridge (task 2.1).

## Decisions

- **openhue-go for the API, not its `Home` facade**: the facade cannot list `zigbee_connectivity`, so the provider uses the generated client and keeps its own HTTP client, which trusts only the Hue root CAs openhue-go ships. The bridge certificate names the bridge ID, not its address, so only the chain is checked.
- **Targets**: a device names a light, room, zone or entertainment area ID. Rooms and zones are one `grouped_light` command. An entertainment area has no grouped light: its lights are told one by one, so each gets what it can do. Streaming to areas is not part of this, see [`add-hue-entertainment-streaming`](../add-hue-entertainment-streaming/).
- **Group capabilities** are those of any of its lights. Rooms and zones have no effects; a running effect on one of their lights is stopped before the group command.
- **State**: lights and groups are read every 10 seconds (5 after a failure) and listed from memory. Reachability is the `zigbee_connectivity` of the light's device; a light without one counts as reachable.
- **Rate limits**: 20 light and 20 group commands per second, waiting when needed. Signify gives no figure for this API; newer bridges barely limit local clients in the maintainer's experience.
- A command the bridge only partly carries out (207, or errors with 200) fails the device, except "may not have effect" answers, which are logged as a warning (as Home Assistant does): reachability is the status's job.
- `no_effect` is only sent to a light that runs an effect, sending it otherwise can trip up the bridge (home-assistant/core 122165).
- Writing `dimming.brightness` 0 gives the lowest brightness rather than off, so `Action.On == false` has to write `on: false`
- `color_temperature` is in mirek, narrower per light (`mirek_schema`): convert from kelvin and clamp
- A transition is `dynamics.duration`, in milliseconds with 100 ms steps
- A light declares its effects in `effect_values`; `no_effect` stops one. A colour sent with an effect is ignored unless `effects_v2` is used

## Open Questions

None.
