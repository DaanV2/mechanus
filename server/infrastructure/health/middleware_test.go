package health_test

import (
	"context"
	"errors"

	"connectrpc.com/grpchealth"
	"github.com/DaanV2/mechanus/server/infrastructure/health"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type check struct{ err error }

func (c check) HealthCheck(context.Context) error { return c.err }

var _ = Describe("HealthService", func() {
	DescribeTable("reports the health of the server over gRPC",
		func(ctx SpecContext, err error, expected grpchealth.Status) {
			resp, cerr := health.NewHealthService(check{err}).Check(ctx, &grpchealth.CheckRequest{})

			Expect(cerr).ToNot(HaveOccurred())
			Expect(resp.Status).To(Equal(expected))
		},
		Entry("healthy", nil, grpchealth.StatusServing),
		Entry("unhealthy", errors.New("database is gone"), grpchealth.StatusNotServing),
	)
})
