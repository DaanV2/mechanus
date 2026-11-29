package grpc

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/mechanus"
	"github.com/charmbracelet/log"
)

var _ connect.Interceptor = &LoggingInterceptor{}

// LoggingInterceptor sets metadata information in request, response and the logger, and logs failed calls.
// Placed after the [Authenticator], those lines also say who made the call.
type LoggingInterceptor struct{}

// WrapStreamingClient implements connect.Interceptor.
func (m *LoggingInterceptor) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return func(ctx context.Context, s connect.Spec) connect.StreamingClientConn {
		logger := logging.From(ctx).With("procedure", s.Procedure)
		ctx = logging.Context(ctx, logger)
		logger.Debug("streaming client")

		return next(ctx, s)
	}
}

// WrapStreamingHandler implements connect.Interceptor.
func (m *LoggingInterceptor) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return func(ctx context.Context, shc connect.StreamingHandlerConn) error {
		logger := logging.From(ctx).With("procedure", shc.Spec().Procedure)
		ctx = logging.Context(ctx, logger)
		logger.Debug("streaming handler")

		err := next(ctx, shc)
		if err != nil {
			logFailure(logger, err)
		}

		return err
	}
}

// WrapUnary implements connect.Interceptor.
func (m *LoggingInterceptor) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		logger := logging.From(ctx).With("procedure", req.Spec().Procedure)
		ctx = logging.Context(ctx, logger)
		logger.Debug("unary handler")

		resp, err := next(ctx, req)
		if err != nil {
			logFailure(logger, err)

			return resp, err
		}
		if resp != nil && resp.Header() != nil {
			resp.Header().Set("Server", mechanus.SERVICE_NAME)
		}

		return resp, err
	}
}

// logFailure logs a failed call, at a level that says whose problem it is.
func logFailure(logger *log.Logger, err error) {
	logger.Log(failureLevel(err), "call failed", "code", connect.CodeOf(err), "error", err)
}

// failureLevel is Error when the server failed, Warn when it couldn't keep up and Info when the call itself
// was refused. A client that left is only of interest while debugging.
func failureLevel(err error) log.Level {
	if errors.Is(err, context.Canceled) {
		return log.DebugLevel
	}

	switch connect.CodeOf(err) {
	case connect.CodeUnknown, connect.CodeInternal, connect.CodeDataLoss, connect.CodeUnimplemented:
		return log.ErrorLevel
	case connect.CodeResourceExhausted, connect.CodeDeadlineExceeded, connect.CodeUnavailable:
		return log.WarnLevel
	case connect.CodeCanceled:
		return log.DebugLevel
	case connect.CodeInvalidArgument, connect.CodeNotFound, connect.CodeAlreadyExists, connect.CodePermissionDenied,
		connect.CodeFailedPrecondition, connect.CodeAborted, connect.CodeOutOfRange, connect.CodeUnauthenticated:
		return log.InfoLevel
	}

	return log.ErrorLevel
}
