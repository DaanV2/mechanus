# Log in and connect

Part of [Getting started](./README.md). Do this once the server is [installed](./README.md) and running.

## Log in

1. On the server machine, open `http://localhost:8080`.
2. Log in with the admin account:
   - If you passed an admin username and password on the first start (`--initialize.admin.*` flags or `INITIALIZE_ADMIN_*` variables), use those.
   - Otherwise the first start created an `admin` account with a random password and printed it **once** in the log. Look for it in the terminal output, or in `docker logs mechanus`.
3. Change that password from your account page if it was generated or is a placeholder like `change-me`.

The admin account only has to be created once; the account lives in the database, so later starts don't need the admin flags.

## Connect the other devices

On the server machine, log in as an admin and open `/devices`: _Connect a device_ lists the addresses other devices can use, each with a QR code to scan.

- `http://mechanus.local:8080` works on most devices and keeps working when the machine gets another IP.
- Some older phones and TVs can't open `.local` names. Use the address with the IP, for example `http://192.168.1.20:8080`.

Stick to one of the two per device, as a login or pairing is remembered per address.

If the page shows no IP, or you run Docker, find it yourself:

| OS | Command |
| --- | --- |
| Linux | `hostname -I` |
| macOS | `ipconfig getifaddr en0` (Wi-Fi) or `en1` |
| Windows | `ipconfig`, the _IPv4 Address_ of your network adapter |

If a phone or TV can't load the page:

- Check that both are on the same network (guest Wi-Fi is often isolated).
- Allow port `8080` through the firewall of the server machine. Windows asks on the first start of the binary; pick _Private networks_. On Linux with `ufw`: `sudo ufw allow 8080/tcp`.
- If you use the IP, give the server machine a fixed one (a DHCP reservation in your router), so the address doesn't change between sessions.

`mechanus.local` comes from mDNS, which the server answers on UDP port `5353`; allow that through the firewall too. For Docker it needs host networking, see [Docker → LAN discovery](./docker.md#lan-discovery-mdns). The name is set with `--mdns.hostname`.

A TV or tablet used as a screen needs a bit more: [set up a screen](./screen.md), including how to keep it from locking.

## Next steps

- [Battle maps](../configuration/battle-maps.md): put your first scene on the table
- [Integrations](../configuration/integrations.md): lights, music and other devices
- [Database](../configuration/database.md): use PostgreSQL or MySQL instead of the built-in SQLite
- [Config file](../configuration/config-file.md): keep settings in a `config.yaml` instead of flags
- [OpenTelemetry](../configuration/opentelemetry.md): traces, logs and metrics
