package screens_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.opentelemetry.io/otel/attribute"

	"github.com/DaanV2/mechanus/server/engine/devices"
	access "github.com/DaanV2/mechanus/server/engine/screens"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens"
)

var _ = Describe("Connection metrics", func() {
	const (
		name     = "mechanus.screen.connections"
		screenID = "tv-counted"
	)

	It("counts a screen connection while it is open", func(ctx SpecContext) {
		// Only devices: other specs leave user connections that can end at any moment
		paired := attribute.String("connection.type", "device")
		count := func() int64 { return metrics.Sum(ctx, name, paired) }
		manager := screens.NewScreenManager()

		// Connections of earlier specs end in the background
		Eventually(count).Should(BeZero())

		client := connectScreen(ctx, manager, screenID, &access.ConnectionInfo{Type: devices.DeviceTypeDevice, DeviceID: screenID})
		Eventually(count).Should(BeEquivalentTo(1))

		Expect(client.conn.CloseNow()).To(Succeed())
		Eventually(count).Should(BeZero())
	})
})
