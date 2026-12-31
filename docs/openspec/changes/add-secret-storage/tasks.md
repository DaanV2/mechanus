# Tasks

## 1. Key and encryption

- [ ] 1.1 Add the `secrets` config set (`secrets.encryption` default true, `secrets.key`, `secrets.key-file`) and register it in `cmd/server.go`; verify the generated settings reference lists them
- [ ] 1.2 Add `infrastructure/secrets`: load the key in the order of the spec, create the state folder if missing and `secrets.key` in it, encrypt and decrypt the stored form; verify with unit tests for the key sources, bad keys, an unwritable folder, another row's value and a changed value
- [ ] 1.3 Keep `secrets.key` out of the file `mechanus config save` writes, which holds every resolved setting; verify with a test that runs it with `SECRETS_KEY` set
- [ ] 1.4 Logs: key file created (path), key source, `Warn` when encryption is off; verify no key or value appears in logs or errors with a test
- [ ] 1.5 Document the key and its sources, turning encryption off, backups and the Windows permissions in docs/configuration; verify with `just server documentation-check`

## 2. Encrypted storage

- [ ] 2.1 Add the encrypted `StorageProvider` to `keyvalue` and use it for the signing keys in `components/build.go`; verify with an integration test that the stored row is not readable and loads again
- [ ] 2.2 Add the pass at start (check all, then encrypt plain rows) before the key manager loads; verify with component tests for upgrade, lost key, other key and encryption off, and that a failed start changes no row
- [ ] 2.3 Span `secrets.prepare`, `Info` with the number of secrets encrypted; verify with a tracing test and add the span to docs/configuration/opentelemetry.md
- [ ] 2.4 Document what happens on upgrade and with a lost or wrong key, in docs/getting-started; verify the steps against a local run

## 3. Reset command

- [ ] 3.1 Add `mechanus secrets reset`, which deletes encrypted secrets only after confirmation; verify with a component test for both answers
- [ ] 3.2 Log the number of secrets deleted at `Info`; verify with a test
- [ ] 3.3 Document the command next to the lost key steps; verify it runs as written

## 4. Installs and checks

- [ ] 4.1 In docs/getting-started/docker.md, say that the `/app/.local` volume is needed with PostgreSQL and MySQL too, or `SECRETS_KEY`; verify the documented commands start twice on PostgreSQL
- [ ] 4.2 Run `just server lint`, `just server test`, `just server vet` and `just server vulncheck` and fix every reported issue

## Workflow follow-up

- Record anything deferred in an open change.
- Archive the change and update the milestone list in docs/openspec/README.md.
