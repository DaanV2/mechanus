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

var meter = otel.Meter("github.com/DaanV2/mechanus/server/infrastructure/transport/grpc")

// loginFailed counts the failed logins. Creating it only fails for an invalid name, which the tests would catch.
var loginFailed, _ = meter.Int64Counter("mechanus.login.failures",
	metric.WithDescription("Logins that were refused"),
	metric.WithUnit("{login}"),
)

// countLoginFailure counts a refused login. Without the username: it is unbounded, and what was typed.
func countLoginFailure(ctx context.Context, reason string) {
	loginFailed.Add(ctx, 1, metric.WithAttributes(attribute.String("reason", reason)))
}
