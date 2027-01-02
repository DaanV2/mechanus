package grpc

import (
	"context"
	"net/http"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

var _ connect.Interceptor = &Authenticator{}

const (
	AuthenticatorLogger logging.Prefixed = "jwt-middleware"
)

// Authenticator checks incoming requests and validates the jwt if present
// The result is stored on the context and can be retrieved with [authentication.JWTFromContext].
type Authenticator struct {
	jwtService *authentication.JWTService
}

// NewAuthenticator builds a new Authenticator Interceptor.
func NewAuthenticator(jwtService *authentication.JWTService) *Authenticator {
	return &Authenticator{
		jwtService: jwtService,
	}
}

// WrapStreamingClient implements connect.Interceptor.
func (j *Authenticator) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return func(ctx context.Context, s connect.Spec) connect.StreamingClientConn {
		// TODO: See how we can inject the JWT into the request headers
		return next(ctx, s)
	}
}

// WrapStreamingHandler implements connect.Interceptor.
func (j *Authenticator) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return func(ctx context.Context, conn connect.StreamingHandlerConn) error {
		ctx = j.validateAndInject(ctx, conn.RequestHeader())

		return next(ctx, conn)
	}
}

// WrapUnary implements connect.Interceptor.
func (j *Authenticator) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, ar connect.AnyRequest) (connect.AnyResponse, error) {
		ctx = j.validateAndInject(ctx, ar.Header())

		return next(ctx, ar)
	}
}

// validateAndInject retrieves the bearer jwt from the request, validates it and stores the result on the context
// Which can be retrieved with [authentication.JWTFromContext].
func (j *Authenticator) validateAndInject(ctx context.Context, headers http.Header) context.Context {
	jwtStr := authentication.BearerFromHeaders(headers)
	if jwtStr == "" {
		return ctx
	}

	token, err := j.jwtService.Validate(ctx, jwtStr)
	if token == nil {
		// The token couldn't be parsed at all (malformed, expired, bad signature, ...), treat the request as anonymous
		logging.From(ctx).Debug("could not parse jwt", "error", err)

		return ctx
	}

	claims, ok := authentication.GetClaims(token.Claims)
	if !ok {
		AuthenticatorLogger.From(ctx).Error("somehow the claims are not expect as it should")

		return ctx
	}

	// Tokens with a limited scope (e.g. refresh only) can't be used to access the API
	valid := err == nil && claims.HasScope(authentication.ScopeAll)
	// Every line of the request says who made it, handlers don't add it again. A refused token is not who
	// made it, so that is a field of its own.
	logger := logging.From(ctx)
	if valid {
		logger = logger.With("userId", claims.User.ID, "userName", claims.User.Name)
	} else {
		logger = logger.With("tokenUserId", claims.User.ID)
	}
	ctx = authentication.ContextWithJWT(ctx, claims, valid)
	ctx = logging.Context(ctx, logger)
	if valid {
		trace.SpanFromContext(ctx).SetAttributes(attribute.String("user.id", claims.User.ID))
	}

	return ctx
}
