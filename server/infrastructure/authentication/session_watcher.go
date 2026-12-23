package authentication

import (
	"context"
	"errors"
	"time"

	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

var tracer = otel.Tracer("github.com/DaanV2/mechanus/server/infrastructure/authentication")

var (
	// ErrTokenExpired is why a connection ends when the token it was opened with expired.
	ErrTokenExpired = errors.New("token expired")
	// ErrSessionOver is why a connection ends when the session (JTI) of its token was revoked.
	ErrSessionOver = errors.New("session no longer valid")
)

// SessionWatcher tells when the token a long lived connection was opened with is no longer accepted, so the connection
// doesn't outlive it.
type SessionWatcher struct {
	jwts     *JWTService
	interval time.Duration
}

// NewSessionWatcher creates a new SessionWatcher that checks for a revoked session every interval, never when it is 0.
func NewSessionWatcher(jwts *JWTService, interval time.Duration) *SessionWatcher {
	return &SessionWatcher{jwts: jwts, interval: interval}
}

// Watch waits until the token is no longer accepted, and returns [ErrTokenExpired] or [ErrSessionOver]. It returns nil
// when ctx, that of the connection, ended first. A zero expiresAt is a token that doesn't expire.
func (w *SessionWatcher) Watch(ctx context.Context, token string, expiresAt time.Time) error {
	var expired <-chan time.Time
	if !expiresAt.IsZero() {
		timer := time.NewTimer(time.Until(expiresAt))
		defer timer.Stop()
		expired = timer.C
	}

	var check <-chan time.Time
	if w.interval > 0 {
		ticker := time.NewTicker(w.interval)
		defer ticker.Stop()
		check = ticker.C
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-expired:
			logging.From(ctx).Info("closing the connection, its token expired")

			return ErrTokenExpired
		case <-check:
			if !w.valid(ctx, token) {
				return ErrSessionOver
			}
		}
	}
}

// valid validates the token of a connection again. A trace of its own, linked to the connection: the connection's
// trace would otherwise grow for as long as it lasts.
// A session that expired or was revoked is how a connection is meant to end, so the span doesn't fail over it.
func (w *SessionWatcher) valid(ctx context.Context, token string) bool {
	ctx, span := tracer.Start(ctx, "authentication.CheckSession", trace.WithNewRoot(), trace.WithLinks(trace.LinkFromContext(ctx)))
	defer span.End()

	_, err := w.jwts.Validate(ctx, token)
	if err == nil || ctx.Err() != nil { // The connection ended while checking
		return true
	}
	span.SetAttributes(attribute.Bool("session.valid", false))
	logging.From(ctx).Info("closing the connection, its session is no longer valid", "error", err)

	return false
}
