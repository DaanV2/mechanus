# Tasks

## 1. Metrics

- [x] 1.1 Add instruments for device instruction duration and failures (by kind and integration), connected screens and failed logins; verify with a metric reader in unit tests
- [ ] 1.2 List them in `docs/configuration/opentelemetry.md` and add a dashboard to `docker/grafana/dashboards/`; verify it shows data under `just dev`
- [x] 1.3 Run `just server lint`, `just server test`, `just server vet` and `just server vulncheck` and fix every reported issue

## 2. Browser errors

- [x] 2.1 Decide what happens with errors in the browser clients, in design.md
- [x] 2.2 Fail a Playwright test when a page has an uncaught error or logs one, in client/tests and tests/; verify with a spec per suite that provokes one and both suites passing
- [x] 2.3 Run `just client lint` and `npm run check` in client/ and fix every reported issue

## 3. Log keys

- [x] 3.1 Let the authenticator add the user once, as `userId` / `userName`, without handlers repeating it; verify with a component test on a failed call
- [x] 3.2 Go through the handlers that log and return a failed call: drop the lines the interceptor's line already covers, and give the rest the level of their code; verify with a component test per handler changed

## 4. Span attribute keys

- [ ] 4.1 Move the span attribute keys that `application` and `services/scenes` both define to one shared package, and remove the TODO in `services/scenes/tracing.go`; verify the tracing and metrics tests pass and the names stay the same

## Workflow follow-up

- Record anything deferred in an open change, then archive this one and update the milestone list in docs/openspec/README.md.
