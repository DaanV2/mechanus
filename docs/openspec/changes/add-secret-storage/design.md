# Design

## Context

- `keyvalue.DBStorage` stores any type as bytes under `app/<type>/<id>`. The only secrets in it are the JWT signing keys, as plain PEM
- Settings come from flags, environment variables and `config.yaml`, which the server only reads, so secrets it obtains while running cannot go there
- Mechanus runs as a binary, a service under a system user and a container, see [install docs](../../../getting-started/README.md)

## Goals / Non-Goals

**Goals:**

- No setup for a documented install
- Code that uses a secret does not know whether or how it is encrypted

**Non-Goals:**

- Protecting against someone with access to the running machine or to both the database and the key
- Changing the encryption key: not planned. The stored key ID leaves room for it
- OS secret stores

## Decisions

**Database, not an OS secret store.** Windows Credential Manager is per user while the documented task runs as `SYSTEM`, a Linux service under a `nologin` user usually has no unlocked Secret Service, and containers have none.

**AES-256-GCM from the standard library,** with a random nonce per write and the row's key as additional data. No new dependency. Passphrases and key derivation are left out: the key is 32 random bytes, base64.

**Stored form.** An encrypted value is a magic prefix that starts with a NUL byte, a format version, a key ID (first bytes of the SHA-256 of the key), the nonce and the ciphertext. A value without the prefix is plain text, which covers rows written before this change and with encryption off.

**A wrapper on the key-value store.** `infrastructure/secrets` loads the key and encrypts; `keyvalue` gets an encrypted `StorageProvider` that the signing keys, and later integrations, use. Alternative: encrypt inside `KeyData`, which every new secret would have to repeat.

**One pass at start, in `BuildServer` before anything reads a secret.** For each prefix of a secret type, listed in `components/secrets.go`, it checks that encrypted rows can be read, then encrypts plain rows. Each row is updated on its own, so an interrupted pass is finished by the next start. The check comes first and covers all rows, so a wrong key changes nothing.

**Key file `secrets.key` in the state folder,** next to the SQLite database, also for PostgreSQL and MySQL. Created with an exclusive create and mode `0600`. Alternative: the config folder, which users edit, share and mount from the host.

**Encryption on by default with an opt-out,** rather than only when a key is supplied: most installs would never supply one.

**The key is left out of written config files.** The server also writes `config.yaml` by itself when there is none, so both that and `config save` go through `config.Save`, which drops settings marked as never saved unless the file already holds them.

**Turning it off does not decrypt.** Encrypted rows stay until they are written again, so the key is still needed for them.

**Observability.** Span `secrets.prepare` around the pass, marked failed when it fails. `Info`: key file created (path), which source the key came from, number of secrets encrypted, number reset. `Warn`: encryption is off. The key, the secret values and the raw rows stay out of logs, spans and errors.

## Risks / Trade-offs

- [A backup of the data folder holds the key and the SQLite database] → document it; `SECRETS_KEY` or `SECRETS_KEY_FILE` keeps the key elsewhere
- [Docker with an external database and no volume loses the key on update] → document the volume; the start error names `SECRETS_KEY`
- [`0600` does nothing on Windows, the file gets the folder's permissions] → document it
- [`--secrets.key` shows the key in the process list] → document the environment variable and the file

## Migration Plan

Plain signing keys are encrypted at the first start. An older version cannot read them: to go back, run the reset command first, then everyone logs in again, screens are paired again and API tokens are created again.
