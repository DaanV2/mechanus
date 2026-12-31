# Proposal

## Why

Milestone M6 (Polish & release). Clients need the server's IP address typed in, and `mechanus server` doesn't announce itself over mDNS although the spec says it does.

## What Changes

- The server announces itself over mDNS and answers for `mechanus.local`
- The devices page shows the addresses other devices can open, with a QR code

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `distribution`: the LAN announcement resolves `mechanus.local`, and the app shows how to connect

## Impact

- server: mDNS responder and lifecycle, `DeviceService.ListAddresses`
- client: devices page
