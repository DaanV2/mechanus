package grpc_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	util_test "github.com/DaanV2/mechanus/server/tests/util"
)

var metrics *util_test.Metrics

var _ = BeforeSuite(func() {
	metrics = util_test.InstallMetrics()
})

func Test_GRPC(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Component: gRPC Suite")
}
