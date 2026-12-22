# Design

## Decisions

- Touch mode and lock apply to paired device connections. The server can't tell a finger from a mouse, and a logged-in user looking at a screen acts with their own rights.
- The lock is scene state (`scenes.State.TouchLocked`), like the movement lock, and part of the screen instruction so screens learn of it.
- `control` takes `touch_user` (account ID) or `touch_role: gm`. The role only grants moves inside the server's controller: the connection stays a device, so fog and hidden entities are unchanged.

## Open Questions

- **Ping and measure gestures.** Neither exists yet; there is only a `Ping` message the server echoes to the screen, which no client draws. Suggestion: long press pings, long press then drag measures. Should a ping show on every screen of the scene, or only the one touched?
- **Other roles.** Should `touch_role` accept `player` (any token some player controls), for a table all players share? Today it takes one account or the GM.
- **Naming the account.** `touch_user` takes an account ID, which `users.v1.UserService/List` returns but the app does not show. Should it take a username instead?
- **Lock across scenes.** The lock belongs to the active scene, so activating another scene or resetting this one lifts it. Should it stay on until the GM unlocks it?
- **Handout scrolling (task 1.6).** Should a touch screen scroll a long handout on the info board, which cuts it off today? If so, in which touch modes, and do other screens follow?
