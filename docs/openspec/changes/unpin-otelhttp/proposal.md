# Proposal

## Why

Parking lot (no milestone). `otelhttp` is held at 0.72.0. From 0.73.0 it records `url.query` on HTTP server spans and only redacts a few signature parameters, so invite IDs would reach the traces. Recording it is intentional upstream ([open-telemetry/opentelemetry-go-contrib#10122](https://github.com/open-telemetry/opentelemetry-go-contrib/pull/10122)). An opt-out, `WithDisableURLQuery()`, was proposed but not merged on 2026-12-20 ([open-telemetry/opentelemetry-go-contrib#10612](https://github.com/open-telemetry/opentelemetry-go-contrib/pull/10612), issue [#10611](https://github.com/open-telemetry/opentelemetry-go-contrib/issues/10611)).

## What Changes

- Upgrade `otelhttp` past 0.72.0 while keeping query strings out of spans: with the upstream opt-out, or with our own middleware if there is none
- Remove the Dependabot ignore of 0.73.x
- No behaviour change

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

- server/go.mod, server/infrastructure/telemetry/middleware.go, .github/dependabot.yml
