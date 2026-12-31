package eventapi_test

import (
	"strconv"

	"github.com/DaanV2/mechanus/server/application/services/eventapi"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Hub", func() {
	It("disconnects a client that doesn't read, without holding up the others", func(ctx SpecContext) {
		hub := eventapi.NewHub()
		token := &eventapi.Token{ID: "prop", Scopes: eventapi.Scopes{eventapi.ScopeAllEvents}}
		slow, err := hub.Subscribe(token)
		Expect(err).ToNot(HaveOccurred())
		reading, err := hub.Subscribe(token)
		Expect(err).ToNot(HaveOccurred())

		for i := range 1000 {
			hub.CharacterTokenChanged(ctx, strconv.Itoa(i))
			Expect(reading.Events()).To(Receive())
		}

		Expect(slow.Ended()).To(BeClosed())
		Expect(slow.Err()).To(MatchError(eventapi.ErrTooSlow))
		Expect(reading.Ended()).ToNot(BeClosed())
	})
})
