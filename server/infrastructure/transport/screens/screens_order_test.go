package screens_test

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"google.golang.org/protobuf/proto"

	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	access "github.com/DaanV2/mechanus/server/engine/screens"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens/state"
	screensv1 "github.com/DaanV2/mechanus/server/proto/screens/v1"
	"github.com/coder/websocket"
)

// numberedState is a screen state that can be told apart by its number.
func numberedState(n int) *state.ScreenState {
	st := state.NewScreenState()
	st.View.Kind = scenes.ViewScenery
	st.View.Component = strconv.Itoa(n)

	return st
}

func stateNumber(st *screensv1.ScreenState) int {
	GinkgoHelper()
	n, err := strconv.Atoi(st.GetView().GetComponent())
	Expect(err).ToNot(HaveOccurred())

	return n
}

var _ = Describe("Delivery order", func() {
	const states = 100 // With 100 replies, still fits the queue of a connection

	var (
		manager *screens.ScreenManager
		handler *screens.ScreenHandler
		user    *access.ConnectionInfo
	)

	BeforeEach(func(ctx SpecContext) {
		manager = screens.NewScreenManager()
		handler = manager.GetOrCreate("tv")
		handler.SetState(ctx, numberedState(0))
		user = &access.ConnectionInfo{ID: "user-1", Type: devices.DeviceTypeUser}
	})

	It("delivers rapid state changes in the order they were made", func(ctx SpecContext) {
		client := connectScreen(ctx, manager, "tv", user)

		// Without pauses, so that writes able to overtake each other would do so
		go func() {
			defer GinkgoRecover()
			for i := 1; i <= states; i++ {
				handler.SetState(ctx, numberedState(i))
			}
		}()

		for i := 1; i <= states; i++ {
			Expect(stateNumber(client.read(ctx).GetScreenState())).To(Equal(i))
		}
	})

	It("ends on the screen's state when changes are made concurrently", func(ctx SpecContext) {
		client := connectScreen(ctx, manager, "tv", user)

		const concurrent = 100
		var wg sync.WaitGroup
		for i := 1; i <= concurrent; i++ {
			wg.Go(func() { handler.SetState(ctx, numberedState(i)) })
		}
		wg.Wait()

		var last int
		for range concurrent {
			last = stateNumber(client.read(ctx).GetScreenState())
		}
		Expect(last).To(Equal(stateNumber(handler.State())))
	})

	It("never sends an initial setup reply with an older state than was sent before", func(ctx SpecContext) {
		client := connectScreen(ctx, manager, "tv", user)

		const requests = 100
		sent := make(chan struct{})
		go func() {
			defer GinkgoRecover()
			defer close(sent)
			for range requests {
				client.send(ctx, &screensv1.ClientMessage{Action: &screensv1.ClientMessage_InitialSetupRequest{
					InitialSetupRequest: &screensv1.InitialSetupRequest{},
				}})
			}
		}()
		go func() {
			defer GinkgoRecover()
			for i := 1; i <= states; i++ {
				handler.SetState(ctx, numberedState(i))
			}
		}()

		newest, replies, last := 0, 0, 0
		for replies < requests || last < states {
			msg := client.read(ctx)
			var n int
			if setup := msg.GetInitialSetup(); setup != nil {
				replies++
				n = stateNumber(setup.GetState())
			} else {
				n = stateNumber(msg.GetScreenState())
				last = n
			}
			Expect(n).To(BeNumerically(">=", newest))
			newest = n
		}
		Eventually(sent).Should(BeClosed())
	})

	It("closes a connection that is too far behind, without holding up the sender", func(ctx SpecContext) {
		client := connectScreen(ctx, manager, "tv", user)
		client.conn.SetReadLimit(-1)

		// Far more than the queue and the network buffers hold, while the client reads nothing
		large := strings.Repeat("a", 64*1024)
		start := time.Now()
		for range 1000 {
			st := state.NewScreenState()
			st.View.Component = large
			handler.SetState(ctx, st)
		}
		Expect(time.Since(start)).To(BeNumerically("<", 5*time.Second))

		readCtx, stop := context.WithTimeout(ctx, 10*time.Second)
		defer stop()
		var err error
		received := 0
		for err == nil {
			var data []byte
			if _, data, err = client.conn.Read(readCtx); err == nil {
				Expect(proto.Unmarshal(data, &screensv1.ServerMessages{})).To(Succeed())
				received++
			}
		}
		Expect(websocket.CloseStatus(err)).To(Equal(websocket.StatusTryAgainLater))
		Expect(received).To(BeNumerically("<", 1000))
		Eventually(handler.Connections).WithTimeout(10 * time.Second).Should(BeEmpty())
	})
})
