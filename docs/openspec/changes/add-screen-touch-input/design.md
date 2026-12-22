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

- **Handout scrolling.** A handout that does not fit scrolls on a screen somebody can operate (a logged-in user, or a paired touch screen in `view` or `control` that is not locked). Each screen scrolls on its own and nothing is sent: reading on a phone does not move the table. A TV without touch keeps cutting the text off.

- **Own view.** A user's own device pans and zooms by itself; it follows the target's camera until then, with "Follow table" to go back. The GM has a "Move the table" toggle, off by default and not remembered, as screen view panning is the only way to frame a table remotely. Paired screens move the camera of their target as before. The server refuses camera changes of users who are not GMs.

- **Lock across scenes.** Switching to another scene or campaign, or resetting the scene, lifts the lock, and coming back does not restore it. A variant switch or a server restart keeps it.

## Open Questions

- **Other roles.** Should `touch_role` accept `player` (any token some player controls), for a table all players share? Today it takes one account or the GM.
- **Naming the account.** `touch_user` takes an account ID, which `users.v1.UserService/List` returns but the app does not show. Should it take a username instead?
