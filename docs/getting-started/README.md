# Install Mechanus

Mechanus is one server that runs on a machine in your home network: a Raspberry Pi, NAS, mini PC, desktop or laptop. Every other device at the table (the TV with the battle map, player phones, the GM's laptop) only needs a browser that can reach that machine.

This guide gets that server running from a [GitHub release](https://github.com/DaanV2/mechanus/releases).

## Pick how to run it

Every release ships the same server in two forms:

| | [Docker image](./docker.md) | [Run directly](./binaries.md) |
| --- | --- | --- |
| What you download | `ghcr.io/daanv2/mechanus:<version>` | `mechanus_<version>_<os>_<arch>` archive |
| Runs on | Linux (amd64, arm64); Windows and macOS through Docker Desktop | Linux, Windows and macOS, each on amd64 and arm64 |
| Needs | Docker | Nothing else |
| Updating | Pull the new image, recreate the container | Download the new archive, swap the files |
| Good fit for | A NAS or home server that already runs containers | A laptop or Raspberry Pi, or when you don't want Docker |

Not sure? Use **run directly**: it is one download and one command on every OS. Use **Docker** if the machine already runs other containers.

- **[Run the Docker image →](./docker.md)**
- **[Run the app directly →](./binaries.md)**

Both guides cover Linux, Windows and macOS. Once the server is running, [log in and connect your devices](./connect.md).

