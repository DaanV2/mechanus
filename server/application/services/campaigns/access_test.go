package campaigns_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
)

var _ = Describe("the caller", func() {
	DescribeTable("is a GM with the gm role or higher",
		func(role roles.Role, gm bool) {
			user := &models.User{Roles: []string{role.String()}}

			Expect(campaigns.NewCaller("frodo", user)).To(Equal(campaigns.Caller{UserID: "frodo", GM: gm}))
		},
		Entry("viewer", roles.Viewer, false),
		Entry("user", roles.User, false),
		Entry("gm", roles.GM, true),
		Entry("admin", roles.Admin, true),
	)
})

var _ = Describe("managing a campaign", func() {
	DescribeTable("is for its owner and GMs",
		func(ownerID string, caller campaigns.Caller, allowed bool) {
			campaign := &models.Campaign{OwnerID: ownerID}

			Expect(campaigns.CanManage(caller, campaign)).To(Equal(allowed))
			Expect(campaigns.CanDelete(caller, campaign)).To(Equal(allowed))
		},
		Entry("the owner", "frodo", campaigns.Caller{UserID: "frodo"}, true),
		Entry("a GM", "frodo", campaigns.Caller{UserID: "gandalf", GM: true}, true),
		Entry("someone else", "frodo", campaigns.Caller{UserID: "sam"}, false),
		Entry("a caller without id, of a campaign without owner", "", campaigns.Caller{}, false),
	)
})
