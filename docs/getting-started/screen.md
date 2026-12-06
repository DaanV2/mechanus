# Set up a screen

Part of [Getting started](./README.md). Do this once the server runs and you can [log in](./README.md#2-log-in).

A screen is any device that shows what the table sees: the TV with the battle map, a tablet with scenery, or a phone as an info board. It only needs a browser that can reach the server. You pair it once, then it reconnects by itself.

## Pair the screen

1. On the screen, open the server's address followed by `/devices/pair`, for example `http://192.168.1.20:8080/devices/pair`. [Find the address](./README.md#3-connect-the-other-devices) first if you don't have it.
2. The screen shows a 4-digit code. It is valid for a few minutes and replaced by a new one when it expires, so keep the page open.
3. On another device, log in as an admin and open `/devices`. Enter the code and a name for the screen, such as _Table TV_, and press **Pair device**.
4. The screen continues by itself and the device shows up in the list as _Connected_.

A paired screen stays paired, also after a restart of the browser or the server. Use **Revoke** on the devices page to remove it; the screen drops back to the pairing page. A screen that wasn't used for 30 days has to pair again.

## Choose what it shows

Pairing only connects the screen. Scenes send their content to **targets** of the room, such as `table`. In the _Target_ column of the devices page, type the target the screen should show, and it displays that part of the active scene from the next time a scene instructs its devices. See [Battle maps](../configuration/battle-maps.md) for a first scene and [Scenes and outputs](../architecture/scenes.md) for how targets work.

## Keep it from locking

Mechanus can't stop a TV or tablet from dimming or locking, and a battle map gets no input for hours. [Set the device to stay awake](./screen-sleep.md) before the first session.
