# Tasks

## 1. Split off the rules

- [ ] 1.1 Separate the access and fog rules from the connection and proto code, with unit tests next to them in `engine`
- [ ] 1.2 Add a port in `application` for listing and closing the connections of a device, used by `DeviceService`

## 2. Move the transport code

- [ ] 2.1 Move the rest to `infrastructure/transport/screens`; `go list` shows no import of `infrastructure` or `proto` in `engine`
- [ ] 2.2 Update the tracer and meter scope names, and the docs in docs/architecture and docs/configuration/opentelemetry.md
- [ ] 2.3 Run `just server checks` and the browser tests

## Workflow follow-up

- Record anything deferred in an open change, then archive this one and update the milestone list in docs/openspec/README.md.
