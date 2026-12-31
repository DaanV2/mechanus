package screens_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/screens"
)

var _ = Describe("ConnectionInfo.CanAccess", func() {
	user := func(role string) screens.ConnectionInfo {
		return screens.ConnectionInfo{Type: devices.DeviceTypeUser, Roles: []string{role}}
	}

	DescribeTable("decides whenever a connection may open a screen",
		func(info screens.ConnectionInfo, screenID string, openToPlayers, expected bool) {
			Expect(info.CanAccess(screenID, openToPlayers)).To(Equal(expected))
		},
		Entry("a gm opens any screen", user("gm"), "tv-1", false, true),
		Entry("an admin opens any screen", user("admin"), "tv-1", false, true),
		Entry("a user opens a screen open to players", user("user"), "tv-1", true, true),
		Entry("a user can't open another screen", user("user"), "tv-1", false, false),
		Entry("a device opens its own screen", screens.ConnectionInfo{Type: devices.DeviceTypeDevice, DeviceID: "tv-1"}, "tv-1", false, true),
		Entry("a device can't open another screen", screens.ConnectionInfo{Type: devices.DeviceTypeDevice, DeviceID: "tv-1"}, "tv-2", true, false),
		Entry("a device without device ID can't open a screen", screens.ConnectionInfo{Type: devices.DeviceTypeDevice}, "tv-1", true, false),
		Entry("an unknown connection can't open a screen", screens.ConnectionInfo{}, "tv-1", true, false),
	)
})
