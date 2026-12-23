# Proposal

## Why

Parking lot (no milestone). Observability gaps left after traces and logs were added to the server.

## What Changes

- Metrics of our own: duration and failures of device instructions, connected screens and failed logins, with a Grafana dashboard. Today only HTTP, RPC, database pool and runtime metrics exist
- Errors in the browser clients are only written to the browser console, where no test looks: the Playwright suites fail a test whose page has one. They are not reported to the server
- The authenticator logs the user as `user.id` / `user.name` / `user.valid`, while log keys are camelCase and handlers add `userId` themselves: use one key, once
- Most handlers log a failed call that the logging interceptor logs as well, some at a level that doesn't match whose fault it is: log each once
- The span attribute keys are written out in both `server/application/tracing.go` and `server/application/services/scenes/tracing.go`: move them to one package
- No behaviour change a spec describes

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

- server/application, server/engine/screens, server/infrastructure/transport/grpc, client/tests, tests/, docker/grafana/dashboards
