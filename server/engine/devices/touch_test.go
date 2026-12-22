package devices_test

import (
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/devices"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Touch settings", func() {
	DescribeTable("accepts",
		func(device devices.Device) {
			device.Kind = devices.KindScreen
			Expect(device.ValidateTouch()).To(Succeed())
		},
		Entry("none set", devices.Device{}),
		Entry("off", devices.Device{Touch: devices.TouchNone}),
		Entry("view", devices.Device{Touch: devices.TouchView}),
		Entry("control as a user", devices.Device{Touch: devices.TouchControl, TouchUser: "user-1"}),
		Entry("control as the gm", devices.Device{Touch: devices.TouchControl, TouchRole: roles.GM}),
	)

	DescribeTable("rejects",
		func(device devices.Device) {
			room := devices.NewRoom("room", "Room")
			device.ID = "tv"
			room.AddDevice(&device)
			Expect(room.CheckLoaded()).To(MatchError(devices.ErrInvalidTouch))
		},
		Entry("an unknown mode", devices.Device{Kind: devices.KindScreen, Touch: "drag"}),
		Entry("control without anyone to act as", devices.Device{Kind: devices.KindScreen, Touch: devices.TouchControl}),
		Entry("control as both", devices.Device{Kind: devices.KindScreen, Touch: devices.TouchControl, TouchUser: "user-1", TouchRole: roles.GM}),
		Entry("control as another role", devices.Device{Kind: devices.KindScreen, Touch: devices.TouchControl, TouchRole: roles.User}),
		Entry("a user without control", devices.Device{Kind: devices.KindScreen, TouchUser: "user-1"}),
		Entry("control on a light", devices.Device{Kind: devices.KindLight, Touch: devices.TouchControl, TouchRole: roles.GM}),
	)
})
