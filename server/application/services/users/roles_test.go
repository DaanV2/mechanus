package users_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/DaanV2/mechanus/server/application/services/users"
)

var _ = Describe("CheckRoles", func() {
	It("drops duplicates", func() {
		Expect(users.CheckRoles("admin", "other", []string{"user", "gm", "user"})).To(Equal([]string{"user", "gm"}))
	})

	DescribeTable("refuses",
		func(id string, names []string, expected error) {
			_, err := users.CheckRoles("admin", id, names)
			Expect(err).To(MatchError(expected))
		},
		Entry("no roles", "other", []string{}, users.ErrNoRoles),
		Entry("the device role", "other", []string{"device"}, users.ErrDeviceRole),
		Entry("removing the own admin role", "admin", []string{"user"}, users.ErrRemoveOwnAdmin),
	)

	It("refuses an unknown role", func() {
		_, err := users.CheckRoles("admin", "other", []string{"wizard"})
		Expect(err).To(HaveOccurred())
	})
})
