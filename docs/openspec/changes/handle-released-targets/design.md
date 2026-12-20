# Design

## Context

Transitions already compute released targets; drivers do not act on them.

## Decisions

- The behaviour is one of `reset` (go to an idle state), `stop` or `keep` (keep the last instruction)
- Each device kind has a default: a screen resets to blank, music stops, lights and custom devices keep their last instruction
- A device in the room file can override the default of its kind. It is authored configuration, so it goes on `devices.Device`, not in the scene state

## Open Questions

- What do `reset` and `stop` do for a light and for a custom device, when the room file asks for them? A light could turn off; an MQTT device could have its retained message cleared. Is every behaviour allowed for every kind, or is a combination without a meaning reported as an invalid room file?
