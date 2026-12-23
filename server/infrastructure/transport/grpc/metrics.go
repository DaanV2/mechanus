package grpc

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// Why a login failed, the values of the "reason" metric attribute.
const (
	loginInvalidCredentials = "invalid_credentials" //nolint:gosec // G101: a metric attribute, not a credential
	loginLockedOut          = "locked_out"
	loginServerError        = "error"
)

var (
	tracer = otel.Tracer("github.com/DaanV2/mechanus/server/infrastructure/transport/grpc")
	meter  = otel.Meter("github.com/DaanV2/mechanus/server/infrastructure/transport/grpc")
)

// updateStreams counts the pages that follow changes. Creating it only fails for an invalid name, which the tests
// would catch.
var updateStreams, _ = meter.Int64UpDownCounter("mechanus.update.streams",
	metric.WithDescription("Open pages that follow changes"),
	metric.WithUnit("{stream}"),
)

// loginFailed counts the failed logins. Creating it only fails for an invalid name, which the tests would catch.
var loginFailed, _ = meter.Int64Counter("mechanus.login.failures",
	metric.WithDescription("Logins that were refused"),
	metric.WithUnit("{login}"),
)

// countUpdateStream counts a stream as open, until the returned function is called.
func countUpdateStream(ctx context.Context) (ended func()) {
	ctx = context.WithoutCancel(ctx)
	updateStreams.Add(ctx, 1)

	return func() { updateStreams.Add(ctx, -1) }
}

// countLoginFailure counts a refused login. Without the username: it is unbounded, and what was typed.
func countLoginFailure(ctx context.Context, reason string) {
	loginFailed.Add(ctx, 1, metric.WithAttributes(attribute.String("reason", reason)))
}
