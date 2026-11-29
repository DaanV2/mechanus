# Tasks

## 1. Metrics

- [ ] 1.1 Add instruments for device instruction duration and failures (by kind and integration), connected screens and failed logins; verify with a metric reader in unit tests
- [ ] 1.2 List them in `docs/configuration/opentelemetry.md` and add a dashboard to `docker/grafana/dashboards/`; verify it shows data under `just dev`
- [ ] 1.3 Run `just server lint`, `just server test`, `just server vet` and `just server vulncheck` and fix every reported issue

## 2. Browser errors

- [ ] 2.1 Decide how clients report errors (who may call, rate limit, what is left out) in design.md
- [ ] 2.2 Report uncaught client errors to the server and log them; verify with a Playwright test, a component test for the policy and the docs updated
- [ ] 2.3 Run `just client lint` and `npm run check` in client/, and the server checks, and fix every reported issue

## 3. Log keys

- [ ] 3.1 Let the authenticator add the user once, as `userId` / `userName`, without handlers repeating it; verify with a component test on a failed call
- [ ] 3.2 Go through the handlers that log and return a failed call: drop the lines the interceptor's line already covers, and give the rest the level of their code; verify with a component test per handler changed

## Workflow follow-up

- Record anything deferred in an open change, then archive this one and update the milestone list in docs/openspec/README.md.
