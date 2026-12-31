# Design

## Context

Browsers resolve `.local` names but cannot browse mDNS services. The server's mDNS code was only run by `mechanus mdns server`, and named its host `mechanus`, so `mechanus.local` didn't resolve.

## Decisions

- **`http://mechanus.local:<port>` plus a QR code**: the server answers for its name, and the devices page shows the addresses with a QR code. A native wrapper was rejected: a new app to ship that doesn't cover TV browsers. A helper page can't browse mDNS either.
- A device therefore gets the address by typing a short name or scanning, not without any input.
- **The LAN IP is offered next to the name**, as some older phones and TVs don't resolve `.local`.
- **The server gives hosts, the client adds scheme and port**: the client knows where it was opened, also behind a published Docker port.

## Open Questions

None.
