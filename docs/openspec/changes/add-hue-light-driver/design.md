# Design

## Context

The provider interface, capabilities and shared driver exist, see [light providers](../../../architecture/scene-service.md#light-providers). The facts below come from third-party descriptions of the CLIP v2 API (openhue-api, aiohue), not from Signify's documentation: check them against a bridge.

## Decisions

- A Hue app key the server obtains itself goes in secret storage ([`add-secret-storage`](../add-secret-storage/proposal.md)), not in a file it writes
- Writing `dimming.brightness` 0 gives the lowest brightness rather than off, so `Action.On == false` has to write `on: false`
- `color_temperature` is in mirek, 153 to 500, narrower per light (`mirek_schema`): convert from kelvin and clamp
- A transition is `dynamics.duration`, in milliseconds with 100 ms steps
- A light declares its effects in `effect_values` (such as `candle` and `fire`); `no_effect` stops one. A colour sent with an effect is ignored unless `effects_v2` is used

## Open Questions

- Where does reachability come from, probably the `zigbee_connectivity` resource?
- What rate limits does the bridge have, and should a target bound to many lights use `grouped_light`?
