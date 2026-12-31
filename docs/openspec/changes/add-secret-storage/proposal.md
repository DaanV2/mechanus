# Proposal

## Why

Parking lot (no milestone). Integrations will store secrets that the server obtains while running, such as a Hue app key or a Spotify refresh token, and the private keys that sign logins are stored in the database as plain text today. They need one place that is encrypted without asking users to set anything up.

## What Changes

- Secrets are kept in the database, encrypted with a key that is not in the database
- Without any setup the server creates a key file in its data folder on first start
- The key can be supplied through `SECRETS_KEY` or `SECRETS_KEY_FILE` instead
- Encryption is on by default and can be turned off with `secrets.encryption=false`
- Stored signing keys are encrypted at the next start, nobody has to log in again
- The server refuses to start when it holds encrypted secrets it cannot read, and `mechanus secrets reset` removes them
- **BREAKING**: Docker with PostgreSQL or MySQL and no volume on `/app/.local` loses the created key on update, so it needs that volume or `SECRETS_KEY`

Typing secrets into the web app is not part of this: see [`add-secrets-web-entry`](../add-secrets-web-entry/proposal.md).

## Capabilities

### New Capabilities

- `secret-storage`: how the server keeps secrets, which key encrypts them and what happens without it

### Modified Capabilities

None.

## Impact

- `server/infrastructure/secrets` (new), `server/infrastructure/persistence/stores/keyvalue`
- `server/components/build.go`, `server/cmd` (new `secrets reset` command)
- Config set `secrets`
- docs/getting-started and docs/configuration
