# Observability

When something goes wrong during a game, the logs and traces are all there is to find out why. Code that can't be
followed in them isn't done. This page is how to add them; [CLAUDE.md](../../CLAUDE.md#observability) has the
checklist every change goes through. How to switch telemetry on and read it is in
[OpenTelemetry configuration](../configuration/opentelemetry.md).

## What you get for free

These need no code, as long as the context is passed along:

| What                                                       | From                            | Needs                                                |
| ---------------------------------------------------------- | ------------------------------- | ---------------------------------------------------- |
| A span and metrics per HTTP request, health probes aside   | `telemetry.TraceHttpMiddleware` | nothing                                              |
| A span and metrics per RPC                                 | `telemetry.TraceGRPCMiddleware` | registering the service with the shared interceptors |
| A log line per failed RPC                                  | `grpc.LoggingInterceptor`       | the right connect code on the error                  |
| A span per device instruction, and a warning when it fails | `services/devices.Monitor`      | registering the driver through it                    |
| A span per database query                                  | GORM tracing plugin             | `db.WithContext(ctx)`                                |
| A span per lifecycle call (startup, shutdown)              | `lifecycle.Manager`             | adding the component to the manager                  |
| Trace and span ids on log lines                            | `logging.From(ctx)`             | the context of the active span                       |

Everything else you add yourself.

## Logs

Get the logger from the context, so the line carries its trace and the fields added further up (request, procedure,
user):

```go
const SceneLogger logging.Prefixed = "scenes"

logger := SceneLogger.From(ctx, "sceneId", sceneID)
logger.Info("activated scene")
```

Package-level `log.Info(...)` from `charmbracelet/log` has no context: only use it in `cmd/`, `scripts/` and setup
code that has no `ctx` to pass. The linter (`forbidigo`) enforces this, see the exclusions in
[`server/.golangci.yml`](../../server/.golangci.yml); elsewhere, setup code without a context needs a `//nolint`
saying so.

### Levels

| Level   | For                                                                                | Example                                                             |
| ------- | ---------------------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `Debug` | Detail only a developer wants, including anything that happens many times a second | a repository call, a message received                               |
| `Info`  | Something changed that a GM or admin would want to see afterwards                  | scene activated, device paired, user signed in                      |
| `Warn`  | Something is degraded, the server carries on                                       | a device can't be reached, a config file is skipped, a login failed |
| `Error` | The server failed to do what it should                                             | the state couldn't be saved, an internal error                      |
| `Fatal` | The server can't start. Only in `cmd/` and startup code                            |                                                                     |

A client asking for something it may not have, or sending nonsense, is not an `Error`.

### Messages and fields

- A short, constant message in lower case. Values go in key / value pairs, not in the message (no `Infof` with ids).
- Keys are camelCase: `sceneId`, `variantId`, `deviceId`, `accountId`, `screenId`, `entityId`. The error is `error`.
- `userId` and `userName` are who made the request. The authenticator adds them to every line of it, so don't add
  them again. The account that is acted on is `accountId`. A request with a refused token has no `userId`, but
  `tokenUserId`.
- Include the ids needed to find the thing again.
- Log a failure once, where it is handled. Code that returns it wraps it with `fmt.Errorf("context: %w", err)`.
  `grpc.LoggingInterceptor` already logs every failed RPC: a handler only adds a line of its own for ids or detail
  that line lacks, at a level matching the code (`failureLevel`).

## Traces

Add a span when the code:

- is a use case that does several things (the RPC span alone doesn't show which part was slow or failed),
- talks to something outside the process: a device, a broker, a bridge, another service,
- runs without a request around it: a goroutine, a timer, a callback,
- handles one message of a long-lived connection (a stream or WebSocket).

Use one tracer per package, named after its import path. Attribute keys and metrics that several services use are in
`application/observability`. `engine` and `application` use the OpenTelemetry API
directly, which keeps them free of infrastructure.

```go
var tracer = otel.Tracer("github.com/DaanV2/mechanus/server/application/services/scenes")

func (s *Service) Save(ctx context.Context, sceneID string) error {
	ctx, span := tracer.Start(ctx, "scenes.Save", trace.WithAttributes(attribute.String("scene.id", sceneID)))
	defer span.End()

	// Pass ctx on, so the work nests under this span
	if err := s.store.Save(ctx, sceneID); err != nil {
		xtrace.Fail(span, err) // pkg/extensions/xtrace: records err and marks the span failed

		return fmt.Errorf("saving scene %q: %w", sceneID, err)
	}

	return nil
}
```

- Span names are `<area>.<Operation>` and constant: ids are attributes, never part of the name.
- Attribute keys are lower case with dots: `scene.id`, `scene.variant.id`, `device.id`, `device.integration`,
  `screen.id`, `user.id`.
- End a span with a plain `defer span.End()`, and call `xtrace.Fail` where the failure happens. Don't wrap `End`
  in a deferred closure that fails the span over whatever error is returned. A helper without a span of its own
  fails the one on its context: `xtrace.Fail(trace.SpanFromContext(ctx), err)`.
- Fail a span when the server failed at something: storage, a device, a send. A caller asking for something that
  doesn't exist or isn't allowed is no failure, nor is an expired session. When the operation happened but a part
  of it didn't, fail the span of that part (an unreachable device fails `devices.Apply`, not the scene change).
- Work that outlives its request keeps the trace with `context.WithoutCancel(ctx)`. Work on a long-lived connection
  starts a new trace (`trace.WithNewRoot()`) linked to the connection (`trace.WithLinks`), or the connection's trace
  grows without end and only shows up once it closes.

`telemetry.SpanLogger(ctx, name, attributes...)` is a shortcut for `infrastructure`, `components` and `cmd` code: it
starts a span and returns a context and logger that carry the attributes.

## Never log or trace

Logs and spans leave the process, and everyone who can open Grafana can read them. Keep out:

- passwords and password hashes,
- tokens of any kind (access, refresh, device), private keys and pairing codes,
- invite IDs and invite links: holding one is enough to create an account,
- database DSNs and broker URLs that carry credentials,
- request and response bodies, and URLs with their query string,
- the values bound to SQL queries.

Output that must show a secret (the generated admin password) goes through `logging.Console()`, which only prints to
the console. The database already keeps query values out: leave `ParamsFilter` on the GORM logger and
`WithoutQueryVariables` on the tracing plugin as they are.

## Metrics

HTTP, RPC, database pool and Go runtime metrics are automatic. For a number worth graphing over time (how often
something fails, how long a device takes), add an instrument with `otel.Meter(<import path>)`. Keep attribute values
bounded: a device kind or integration is fine, a user or request id is not.

List new metrics, and span names worth searching for, in
[OpenTelemetry configuration](../configuration/opentelemetry.md#what-is-traced-logged-and-measured). Dashboards live
in [`docker/grafana/dashboards/`](../../docker/grafana/dashboards).

## Checking it

- Test what matters: record spans with `tracetest.NewInMemoryExporter`, see
  [`transport/screens/screens_tracing_test.go`](../../server/infrastructure/transport/screens/screens_tracing_test.go). A package-level tracer keeps the first
  provider set, so set it once for the suite and reset the exporter per spec.
- Look at it: `just dev` starts Grafana on http://localhost:3000, with traces in Tempo and logs in Loki.
