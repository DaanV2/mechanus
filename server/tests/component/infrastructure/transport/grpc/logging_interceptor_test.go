package grpc_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"

	"connectrpc.com/connect"
	"github.com/charmbracelet/log"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/grpc"
	usersv1 "github.com/DaanV2/mechanus/server/proto/users/v1"
)

var _ = Describe("LoggingInterceptor", func() {
	DescribeTable("logs a failed call at the level of whose fault it is",
		func(ctx SpecContext, failure error, level string) {
			out := &bytes.Buffer{}
			logger := log.NewWithOptions(out, log.Options{Formatter: log.JSONFormatter})
			handler := (&grpc.LoggingInterceptor{}).WrapUnary(func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) {
				return nil, failure
			})

			_, err := handler(logging.Context(ctx, logger), connect.NewRequest(&usersv1.ListUsersRequest{}))

			Expect(err).To(MatchError(failure))
			var line map[string]any
			Expect(json.Unmarshal(out.Bytes(), &line)).To(Succeed())
			Expect(line).To(HaveKeyWithValue("level", level))
		},
		Entry("internal", connect.NewError(connect.CodeInternal, errors.New("boom")), "error"),
		Entry("an error without a code", errors.New("boom"), "error"),
		Entry("overloaded", connect.NewError(connect.CodeResourceExhausted, errors.New("busy")), "warn"),
		Entry("refused", connect.NewError(connect.CodePermissionDenied, errors.New("no")), "info"),
		Entry("not found", connect.NewError(connect.CodeNotFound, errors.New("no")), "info"),
	)
})
