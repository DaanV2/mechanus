# Design

## Context

Light instructions (`scenes.LightInstruction`), live adjustment, per device settings (`devices.Device.Config`), per device queues, instruction timeouts and device statuses (`devices.Monitor`) exist. There is no notion of a light, and no light driver.

## Goals / Non-Goals

**Goals:** what the three native light drivers have in common, and a way to try it without hardware.

**Non-Goals:** any real protocol; listing lights in the API or the room editor (`add-light-picker`); what happens to released light targets (`handle-released-targets`); an "identify" or blink action, which has no caller without a picker.

## Decisions

- **Domain in `engine/lights`**: `Light{ID, Name, Reachable, Capabilities, Effects}`, `Action{On, Brightness *float64, Color *RGB, Temperature *int, Effect, Fade}` and the function that fits a `LightInstruction` to a light. A nil field means "leave as it is"; an empty `Effect` means no effect, so a running one is stopped. The hex colour is parsed here once; converting to a vendor's colour space stays in that provider.
- **Capabilities are a list**: `brightness`, `color`, `color_temperature`, `fade`, `effects`; on / off needs none. `Effects` names the effects of a light with `effects`. They come from the provider at runtime and are not added to the room file, which is authored configuration.
- **Colour temperature**: a light with `color_temperature` but no `color` gets the temperature (kelvin, 2000 to 6500) closest to the scene's colour; a light with both gets the colour. Scenes can't set a temperature themselves. Hue and Matter both have such white lights.
- **Vendor behaviour stays in the provider**: Hue writes brightness 0 as its minimum, so `On: false` is what turns a light off; rate limits, colour spaces and reachability (not yet verified for either) are the provider's business.
- **Off**: an instruction that is off or has brightness 0 becomes `On: false`, keeping only the fade.
- **Port** in `application/services/lights`: `Provider{ Integration(); Lights(ctx); Set(ctx, lightID, Action) }`. One listing method serves discovery and lookup. Connecting and configuring use the existing `lifecycle` hooks and `integrations.<name>` config sets, so the interface has no methods for them.
- **One driver** in the same package wraps a provider as an `OutputDriver` and `devices.Checker`, registered through `devices.Monitor.Track` like any other. The device's light is `Config["light"]`.
- **The provider owns its lights**: the driver keeps no copy. `Lights` is called for every instruction and every status read (the GM view reads statuses every 10 seconds), so a provider answers from what it keeps in memory and refreshes that itself.
- **Virtual provider** in `infrastructure/outputs/virtual`, integration `virtual`, config set `integrations.virtual`.

## Observability

- Spans: `devices.Apply` already covers an instruction. A provider that calls a device gives that call its own span.
- Logs: `Info` when virtual lights are enabled and for every action a virtual light gets; `Debug` in the driver with what was left out for a light. Failures are logged by `devices.Monitor`, so the driver only returns them.
- No secrets are involved.

## Risks / Trade-offs

- Silently leaving out what a light can't do can hide a wrong binding → the debug log names what was left out.

## Open Questions

None.
