# Design

## Decisions

- Touch mode and lock apply to paired device connections. The server can't tell a finger from a mouse, and a logged-in user looking at a screen acts with their own rights.
- The lock is scene state (`scenes.State.TouchLocked`), like the movement lock, and part of the screen instruction so screens learn of it.
- `control` takes `touch_user` (account ID) or `touch_role: gm`. The role only grants moves inside the server's controller: the connection stays a device, so fog and hidden entities are unchanged.
- Ping is a long press (or click and hold) and a ping tool button; measure is a ruler tool button, then drag. Players often use their own phone or laptop, so logged-in users get the tools too.
- A ping shows on every screen showing that battle map.
- A ruler is private unless its owner turns on "show others"; then it shows on every screen showing that map until released.
- How the ruler counts distance (5e, alternating or straight line) and the size of a square are campaign settings, 5e and 5 ft by default.
- Two fingers always pinch: one person touches a table at a time.
- Neither pings nor rulers are stored.

## Open Questions

- **Other roles.** Should `touch_role` accept `player` (any token some player controls), for a table all players share? Today it takes one account or the GM.
- **Naming the account.** `touch_user` takes an account ID, which `users.v1.UserService/List` returns but the app does not show. Should it take a username instead?
- **Shared camera.** The camera is kept per target, so panning on a phone that shows the same target as the table moves the table too. Should a user's own device pan and zoom for itself only?
- **Lock across scenes.** The lock belongs to the active scene, so activating another scene or resetting this one lifts it. Should it stay on until the GM unlocks it?
- **Handout scrolling (task 1.6).** Should a touch screen scroll a long handout on the info board, which cuts it off today? If so, in which touch modes, and do other screens follow?
