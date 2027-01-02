# mDNS — LAN Service Discovery

Mechanus implements a [Multicast DNS (RFC 6762)](https://datatracker.ietf.org/doc/html/rfc6762) server so clients on the same local network can discover the server automatically, without needing to know its IP address.

## How it works

`mechanus server` joins the mDNS multicast group on every interface that can multicast, announces itself every 30 seconds and answers queries for:

| Query | Answer |
| --- | --- |
| PTR of the service type (`_http._tcp.local`) | the instance, `mechanus._http._tcp.local` |
| SRV and TXT of the instance | the host `mechanus.local` with the web port, and `path` / `version` |
| A of `mechanus.local` | the IPv4 address the server reaches the querier from |

Browsers can't browse for services, but most operating systems resolve `.local` names, so `http://mechanus.local:<port>/` is how a browser finds the server. The configured hostname may be given with or without `.local`.

Replies follow [RFC 6762](https://datatracker.ietf.org/doc/html/rfc6762): to the multicast group, or directly to the sender when it asks for that (§5.4) or is a plain DNS resolver on another port (§6.7).

The server starts without mDNS when it can't listen on port 5353, and logs a warning.

## Addresses shown in the app

The devices page shows the addresses other devices can open, each with a QR code. `DeviceService.ListAddresses` (admins) gives the hosts: the announced name, then the LAN address (the one the default route leaves from). The client adds the scheme and port it was opened on itself, and replaces the server's LAN address with the host of the page, as that is proven to work, unless the page was opened on a loopback host or on the announced name.

## Configuration

| Flag                 | Default            | Description                                     |
| -------------------- | ------------------ | ----------------------------------------------- |
| `--mdns.hostname`    | `mechanus`         | Hostname broadcast in SRV/A records             |
| `--mdns.servicetype` | `_http._tcp.local` | DNS-SD service type                             |
| `--mdns.ipv6`        | `false`            | Also join the IPv6 multicast group (`FF02::FB`) |

The port advertised is whatever port the HTTP server is listening on — it is passed through from the server config automatically.

## Network details

| Parameter              | Value         |
| ---------------------- | ------------- |
| UDP port               | 5353          |
| IPv4 multicast address | `224.0.0.251` |
| IPv6 multicast address | `FF02::FB`    |
| Record TTL             | 120 seconds   |

## Implementation

`infrastructure/transport/mdns.Server` holds one connection per address family. It is part of the lifecycle of the application: it starts listening after initialization and stops before shutdown. The names and the records that only depend on the configuration are prepared once, when the server is created (`service.go`); the A record is made per message, as the address depends on the network and can change. `respond` (`responder.go`) decides what to answer and where to, without touching the network.

`mechanus mdns server` runs only the mDNS server, to test a network.
