# Virtual lights

Pretend lights to try scenes without hardware. They log what they are told.

| Flag                            | Env var                       | Default | Description                            |
| ------------------------------- | ----------------------------- | ------- | -------------------------------------- |
| `--integrations.virtual.lights` | `INTEGRATIONS_VIRTUAL_LIGHTS` | `false` | Adds the lights below, integration `virtual` |

| `light`    | Can do                                                  |
| ---------- | ------------------------------------------------------- |
| `color`    | brightness, colour, colour temperature, fade, effects (`candle`, `fire`) |
| `white`    | brightness, colour temperature, fade                    |
| `dimmable` | brightness, fade                                        |
| `switch`   | on and off                                              |

Part of [Integrations](../integrations.md), which has the settings shared by all of them.
