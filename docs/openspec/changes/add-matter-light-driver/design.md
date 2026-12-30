# Design

## Context

There is no mature Go Matter library, so this means writing a controller: commissioning and fabric management.

## Lighting facts

From the data model files of connectedhomeip (1.4), not the specification text:

- On a lighting device the minimum level defaults to 1: turning off uses the On/Off cluster
- Hue/saturation, XY and colour temperature are separate optional features of Color Control, and a light reports its own mired range: convert from kelvin and clamp
- Native effects are only blink, breathe and the like (Identify), off effects and a colour loop: nothing like `candle`

## Open Questions

- Where does reachability come from, for bridged and for directly commissioned lights?
- What is the unit of `TransitionTime`, probably tenths of a second?
- Which colour features does each light device type require?

## Decisions

- Native Go controller rather than delegating to another hub

## Risks / Trade-offs

- Large scope and protocol complexity → land commissioning and on/off/colour first, behind its own config flag
