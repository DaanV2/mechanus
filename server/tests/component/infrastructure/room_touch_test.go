package infrastructure_test

import (
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/scenestore"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Room file devices", func() {
	DescribeTable("skips a room with a device it can't use, and reports it",
		func(ctx SpecContext, device, message string) {
			dir := GinkgoT().TempDir()
			util_test.WriteRawFile(dir, "rooms/room.yaml", "version: 1\ndevices:\n  tv:"+device+"\n")
			store := scenestore.NewConfigStore(dir, scenestore.RoomID)

			room, err := store.CurrentRoom(ctx)
			Expect(err).ToNot(HaveOccurred())
			Expect(room.Devices).To(BeEmpty())
			Expect(store.Errors()).To(HaveLen(1))
			Expect(store.Errors()[0].Message).To(ContainSubstring(message))
		},
		Entry("an empty entry", "", "device has no settings"),
		Entry("control without anyone to act as", " { id: tv, kind: screen, touch: control }", "touch_user or touch_role"),
	)
})
