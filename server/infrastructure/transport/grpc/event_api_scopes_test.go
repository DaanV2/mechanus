package grpc_test

import (
	"github.com/DaanV2/mechanus/server/application/services/eventapi"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/grpc"
	eventsv1 "github.com/DaanV2/mechanus/server/proto/events/v1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("API token scopes", func() {
	It("has a known name for every scope of the proto", func() {
		for value, name := range eventsv1.Scope_name {
			scope := eventsv1.Scope(value)
			if scope == eventsv1.Scope_SCOPE_UNSPECIFIED {
				continue
			}

			_, err := eventapi.ParseScopes([]string{grpc.ScopeNames[scope]})
			Expect(err).ToNot(HaveOccurred(), name)
		}
	})
})
