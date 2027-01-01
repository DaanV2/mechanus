# OpenTelemetry Configuration

Mechanus server supports OpenTelemetry for distributed telemetry. This allows you to observe and monitor the behavior of your server across different components and services.

## Configuration

OpenTelemetry telemetry is **disabled by default** and must be explicitly enabled through command-line flags or environment variables.

### Available Options

| Flag                  | Environment Variable | Default           | Description                                  |
| --------------------- | -------------------- | ----------------- | -------------------------------------------- |
| `--otel.enabled`      | `OTEL_ENABLED`       | `false`           | Enable OpenTelemetry telemetry               |
| `--otel.endpoint`     | `OTEL_ENDPOINT`      | `localhost:4318`  | OpenTelemetry collector endpoint (OTLP HTTP) |
| `--otel.service-name` | `OTEL_SERVICE_NAME`  | `mechanus-server` | Service name for traces                      |
| `--otel.insecure`     | `OTEL_INSECURE`      | `true`            | Use insecure connection to OTLP collector    |

## Usage

### Starting the server with telemetry enabled

```bash
./mechanus server --otel.enabled=true --otel.endpoint=localhost:4318
```

Or using environment variables:

```bash
export OTEL_ENABLED=true
export OTEL_ENDPOINT=localhost:4318
./mechanus server
```

### Using with OpenTelemetry Collector

To use OpenTelemetry telemetry, you'll need an OpenTelemetry Collector running. Here's a simple docker-compose example:

```yaml
version: "3"
services:
  otel-collector:
    image: otel/opentelemetry-collector:latest
    command: ["--config=/etc/otel-collector-config.yaml"]
    volumes:
      - ./otel-collector-config.yaml:/etc/otel-collector-config.yaml
    ports:
      - "4318:4318" # OTLP HTTP receiver
      - "55679:55679" # zpages extension

  jaeger:
    image: jaegertracing/all-in-one:latest
    ports:
      - "16686:16686" # Jaeger UI
      - "14250:14250" # Jaeger gRPC
```

Example `otel-collector-config.yaml`:

```yaml
receivers:
  otlp:
    protocols:
      http:
        endpoint: 0.0.0.0:4318

processors:
  batch:

exporters:
  jaeger:
    endpoint: jaeger:14250
    tls:
      insecure: true
  logging:
    loglevel: debug

service:
  pipelines:
    traces:
      receivers: [otlp]
      processors: [batch]
      exporters: [jaeger, logging]
    logs:
      receivers: [otlp]
      processors: [batch]
      exporters: [logging]
```

### Viewing Traces

After starting the server with telemetry enabled and an OpenTelemetry Collector + Jaeger backend:

1. Start your services: `docker-compose up -d`
2. Start the Mechanus server with telemetry: `./mechanus server --otel.enabled=true`
3. Make some requests to the server
4. Open Jaeger UI at http://localhost:16686
5. Select "mechanus-server" from the service dropdown
6. Click "Find Traces" to view traces

### Local development (Grafana)

`just dev` also starts [`grafana/otel-lgtm`](../../docker/telemetry.yaml), which receives traces, logs and metrics.
Open Grafana at http://localhost:3000 (admin / admin), go to **Explore** and pick a data source:

- **Tempo**: traces, search for service `mechanus`
- **Loki**: logs, query `{service_name="mechanus"}`; a log line with a `trace_id` links to its trace
- **Prometheus**: metrics, e.g. `http_server_request_duration_seconds_count{job="mechanus"}`

#### Dashboards

Dashboards live as JSON files in [`docker/grafana/dashboards/`](../../docker/grafana/dashboards) and are provisioned
into the **Mechanus** folder by [`docker/grafana/dashboards.yaml`](../../docker/grafana/dashboards.yaml).
Grafana rescans the folder every 10 seconds, so adding or editing a file needs no restart.

To change a dashboard: edit it in Grafana, then **Export → Export as JSON** (leave "Export for sharing externally" off,
so the data source UIDs `prometheus`, `loki` and `tempo` stay as they are) and overwrite the file in the repo.
Saving in the UI alone only stores the change in Grafana's database (`docker/data/`); the next change to the file overwrites it.
Give every new dashboard a fixed `uid` so links to it stay stable.

## What is Traced, Logged and Measured?

The OpenTelemetry integration automatically captures:

### Traces

- **HTTP requests**, named after method and route (`POST /users.v1.UserService/`). Health and readiness probes are left out
- **gRPC/Connect RPC calls** including login, user management, and other services, with `user.id` when signed in
- **Database queries** through the GORM plugin, without the values bound to them
- **Request context propagation** across service boundaries

Spans worth searching for:

| Span | What it covers |
| --- | --- |
| `scenes.Activate`, `scenes.SetVariant`, `scenes.Reset`, `scenes.Adjust`, `scenes.ApplyAdjustment`, `scenes.ClearAdjustment`, `scenes.Exit` | A change of the active scene, including waiting for another change |
| `scenes.SwitchCampaign`, `scenes.CampaignDeleted`, `scenes.Restore` | Playing another campaign (`campaign.id`), restoring the active scene on startup |
| `scenes.MoveEntity`, `scenes.SpawnEntity`, `scenes.PlaceCharacter`, `scenes.RemoveEntity`, `scenes.SetEntityHidden`, `scenes.SetEntityCharacter`, `scenes.SetEntityControllers`, `scenes.SetMovementLock`, `scenes.SetTouchLock`, `scenes.SetLayerGroup`, `scenes.ChangeEntityValues`, `scenes.NextRound`, `primitives.Change`, `primitives.NextRound`, `scenes.SetCamera`, `scenes.SetFogEnabled`, `scenes.AddFogShape`, `scenes.ResetFog`, `scenes.Ping`, `scenes.Measure` | Play on the battle map |
| `audit.Record` | Writing an entry of the audit log of a campaign (`campaign.id`). Failed when it couldn't be written |
| `scenes.Autosave` | Saving the active scene while it is played (`campaign.id`, `scene.id`). A trace of its own, linked to the change that started it |
| `scenes.ShowHandout` | The GM picking a handout |
| `scenes.Refresh` | Devices following a change of the journal, the campaign's distance settings or a character's token (`campaign.id`, `scene.id`) |
| `scenes.Compose` | Building the instructions of a scene, with what is read for it. Failed when the journal, campaign or a character couldn't be read |
| `authoring.SaveScene`, `authoring.SaveRoom`, `scenes.Preview` | The GM writing a scene (`scene.id`) or room file, and previewing a scene |
| `scenes.Dispatch` | Instructing the devices of a change, including the wait for earlier work of those devices |
| `devices.Apply` | One instruction to one device: `device.id`, `device.integration`, `scene.id`, `scene.target` |
| `devices.Update` | A moved token or camera sent to one device: `device.id`, `device.integration` |
| `screen.InitialSetup`, `screen.MoveEntity`, `screen.SetCamera`, `screen.ChangeFog` | A message of a screen, a trace of its own linked to the connection. A refused action has `screen.action.refused` |
| `map_import.Import`, `texture_port.Port` | Importing a map into a scene, copying textures to the shared assets (`scene.id`, `texture.count`, `texture.failed`, `map.missing`) |
| `authentication.CheckSession` | The periodic check of the token of a screen, page or event API connection |
| `pages.Follow` | An open page that wants to hear about topics (`update.topics`), a trace of its own linked to the connection. A refused one has `pages.refused` |
| `updates.Signal` | Telling an open page what changed (`update.topics`), a trace of its own linked to the connection |
| `eventapi.Command` | A command of an event API client (`event_api.command`, `event_api.token.id`), a trace of its own linked to the connection |
| `mdns.announce`, `mdns.answer` | Announcing the server on the LAN every 30 seconds, answering a query (`network.peer.address`) |
| `mqtt.Connected`, `mqtt.PublishSceneEvent` | (Re)connecting to the broker, announcing a scene change |
| `hue.Refresh`, `hue.SetLight` | Reading the lights of the Hue bridge (every 10 seconds, a trace of its own), telling a light, room, zone or area what to do |
| `hue.Discover`, `hue.Pair` | Searching for bridges, asking a bridge for an application key |
| `integrations.Save`, `integrations.Remove`, `integrations.Pair`, `integrations.Discover` | Setting up an integration in the web app |
| `secrets.prepare` | Finding the secrets key at startup, checking the stored secrets and encrypting plain ones. Failed when they can't be read |
| `server.build`, `server.start`, `lifecycle.*` | Startup and shutdown |

To find why a device didn't respond, search Tempo for `{name="devices.Apply" && status=error}`.

### Logs

- **Application logs** from the charm.sh logger are forwarded to OpenTelemetry, the console output stays as configured
- Logs include all structured attributes (key-value pairs), plus the logger prefix and caller
- Log severity levels are mapped to OpenTelemetry severity levels
- Lines logged through `logging.From(ctx)` while a span is active carry its trace and span id, correlating logs and traces
- Failed RPCs are logged with their code: `error` when the server failed, `warn` when it couldn't keep up, `info` when the call was refused
- Secrets stay out: query values, query strings, invite IDs and database passwords are not logged, and the generated admin password is only printed on the console

Under the hood the default logger writes JSON into a bridge (`infrastructure/logging/bridge.go`) that hands every line
to OpenTelemetry and re-renders it on the console. Loggers derived from `log.Default()` before telemetry is set up are not forwarded.

### Metrics

- **HTTP server**: request duration and body sizes (`http_server_*`)
- **RPC server**: call duration per procedure and status (`rpc_server_*`)
- **Database**: connection pool statistics (`go_sql_*`)
- **Go runtime**: memory, GC, goroutines (`go_*`)

And of Mechanus itself, shown on the **Mechanus devices and screens** dashboard:

| Metric | In Prometheus | Attributes | What it measures |
| --- | --- | --- | --- |
| `mechanus.device.instruction.duration` | `mechanus_device_instruction_duration_seconds` | `operation`, `device.kind`, `device.integration` | How long instructing a device took |
| `mechanus.device.instruction.failures` | `mechanus_device_instruction_failures_total` | `operation`, `device.kind`, `device.integration` | Instructions that did not reach their device |
| `mechanus.screen.connections` | `mechanus_screen_connections` | `connection.type` (`user`, `device`, `unknown`) | Open screen connections |
| `mechanus.page.connections` | `mechanus_page_connections` | | Open pages that follow changes |
| `mechanus.event_api.connections` | `mechanus_event_api_connections` | | Connections of the event API |
| `mechanus.login.failures` | `mechanus_login_failures_total` | `reason` (`invalid_credentials`, `locked_out`, `error`) | Refused logins |

`operation` is `apply` for a scene instruction and `update` for a live battle map change (a moved token or camera).
An instruction for a device whose integration isn't configured counts as a failure without a duration.

Metrics are pushed every 60 seconds; set `OTEL_METRIC_EXPORT_INTERVAL` (milliseconds) to change that.

## Production Considerations

For production deployments:

1. Set `--otel.insecure=false` when using TLS with your collector
2. Configure appropriate sampling rates in your OpenTelemetry Collector
3. Ensure your collector can handle the trace volume
4. Consider using a managed telemetry backend (e.g., Jaeger, Zipkin, or cloud providers)

## Troubleshooting

### Traces not appearing

1. Verify the collector endpoint is correct and reachable
2. Check the collector logs for errors
3. Ensure `--otel.enabled=true` is set
4. Check Mechanus server logs for OpenTelemetry initialization messages

### High overhead

1. Configure sampling in your OpenTelemetry Collector
2. Adjust batch processor settings in the collector configuration
3. Consider head-based sampling strategies

