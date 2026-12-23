package events_test

import (
	"context"

	"github.com/DaanV2/mechanus/server/infrastructure/events"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Hooks", func() {
	var (
		hooks *events.Hooks[string]
		calls []string
	)

	record := func(name string) events.Hookfn[string] {
		return func(_ context.Context, e string) { calls = append(calls, name+":"+e) }
	}

	BeforeEach(func() {
		hooks = &events.Hooks[string]{}
		calls = nil
	})

	It("does nothing without registered functions", func(ctx SpecContext) {
		Expect(func() { hooks.Call(ctx, "a") }).ToNot(Panic())
	})

	It("calls every function with the event, in the order they were registered", func(ctx SpecContext) {
		hooks.Register(record("first"))
		hooks.Register(record("second"))

		hooks.Call(ctx, "a")
		hooks.Call(ctx, "b")

		Expect(calls).To(Equal([]string{"first:a", "second:a", "first:b", "second:b"}))
	})

	It("no longer calls a deactivated function", func(ctx SpecContext) {
		first := hooks.Register(record("first"))
		second := hooks.Register(record("second"))
		Expect(first.ID()).ToNot(Equal(second.ID()))

		first.Deactivate()
		hooks.Call(ctx, "a")

		Expect(calls).To(Equal([]string{"second:a"}))
	})

	It("calls nothing once disposed", func(ctx SpecContext) {
		hooks.Register(record("first"))

		hooks.Dispose()
		hooks.Call(ctx, "a")

		Expect(calls).To(BeEmpty())
	})

	It("deactivates every collected subscription", func(ctx SpecContext) {
		subs := &events.Subscriptions{}
		subs.Add(hooks.Register(record("first")), hooks.Register(record("second")))
		hooks.Register(record("third"))

		subs.Dispose()
		hooks.Call(ctx, "a")

		Expect(calls).To(Equal([]string{"third:a"}))
	})
})
