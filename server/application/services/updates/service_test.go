package updates_test

import (
	"context"
	"time"

	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/application/services/updates"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Service", func() {
	const interval = 100 * time.Millisecond

	var service *updates.Service

	BeforeEach(func() {
		service = updates.NewService(interval)
	})

	subscribe := func(topics ...updates.Topic) *updates.Subscription {
		GinkgoHelper()
		sub, err := service.Subscribe(topics...)
		Expect(err).ToNot(HaveOccurred())
		DeferCleanup(sub.Close)

		return sub
	}
	// next returns what changed, nothing when that takes longer than a few intervals
	next := func(ctx context.Context, sub *updates.Subscription) []updates.Topic {
		GinkgoHelper()
		ctx, cancel := context.WithTimeout(ctx, 3*interval)
		defer cancel()
		topics, err := sub.Next(ctx)
		if err != nil {
			Expect(err).To(MatchError(context.DeadlineExceeded))
		}

		return topics
	}

	It("tells only who follows a topic", func(ctx SpecContext) {
		scene, journal, other := subscribe(updates.Scene()), subscribe(updates.Scene(), updates.Journal("a")), subscribe(updates.Journal("b"))

		service.JournalChanged(ctx, "a")

		Expect(next(ctx, journal)).To(Equal([]updates.Topic{updates.Journal("a")}))
		Expect(next(ctx, scene)).To(BeEmpty())
		Expect(next(ctx, other)).To(BeEmpty())
	})

	It("leaves out what only moves on the battle map", func(ctx SpecContext) {
		sub := subscribe(updates.Scene())

		service.SceneChanged(ctx, appscenes.LiveChange{BattleMapOnly: true})
		Expect(next(ctx, sub)).To(BeEmpty())

		service.SceneChanged(ctx, appscenes.LiveChange{})
		Expect(next(ctx, sub)).To(Equal([]updates.Topic{updates.Scene()}))
	})

	It("bundles the topics that changed since", func(ctx SpecContext) {
		sub := subscribe(updates.Journal("a"), updates.Scene())

		service.SceneChanged(ctx, appscenes.LiveChange{})
		service.JournalChanged(ctx, "a")
		service.SceneChanged(ctx, appscenes.LiveChange{})

		Expect(next(ctx, sub)).To(Equal([]updates.Topic{updates.Journal("a"), updates.Scene()}))
		Expect(next(ctx, sub)).To(BeEmpty())
	})

	It("tells the first change at once, and a hundred quick ones in a few times", func(ctx SpecContext) {
		sub := subscribe(updates.Scene())
		started := time.Now()
		service.SceneChanged(ctx, appscenes.LiveChange{})
		Expect(next(ctx, sub)).To(HaveLen(1))
		Expect(time.Since(started)).To(BeNumerically("<", interval))

		var told time.Time // When the last signal came
		signals := make(chan int, 1)
		go func() {
			defer GinkgoRecover()
			count := 0
			for len(next(ctx, sub)) > 0 {
				told = time.Now()
				count++
			}
			signals <- count
		}()
		var changed time.Time
		for range 100 {
			time.Sleep(3 * time.Millisecond)
			changed = time.Now()
			service.SceneChanged(ctx, appscenes.LiveChange{})
		}

		var count int
		Eventually(signals, 5*time.Second).Should(Receive(&count))
		// Sleeping can take longer than asked for, so it is about the time it took
		Expect(count).To(And(BeNumerically(">", 1), BeNumerically("<=", int(time.Since(started)/interval)+1), BeNumerically("<", 50)))
		Expect(told).To(BeTemporally(">=", changed), "the last change got a signal")
	})

	It("isn't held up by who doesn't read", func(ctx SpecContext) {
		slow := subscribe(updates.Scene())

		for range 10_000 {
			service.SceneChanged(ctx, appscenes.LiveChange{})
		}

		Expect(next(ctx, slow)).To(HaveLen(1))
		Expect(next(ctx, slow)).To(BeEmpty())
	}, NodeTimeout(5*time.Second))

	It("keeps what changed when waiting for it was given up", func(ctx SpecContext) {
		sub := subscribe(updates.Scene())
		service.SceneChanged(ctx, appscenes.LiveChange{})
		Expect(next(ctx, sub)).To(HaveLen(1))
		service.SceneChanged(ctx, appscenes.LiveChange{})

		short, cancel := context.WithTimeout(ctx, interval/10)
		defer cancel()
		_, err := sub.Next(short)
		Expect(err).To(MatchError(context.DeadlineExceeded))

		Expect(next(ctx, sub)).To(HaveLen(1))
	})

	It("tells nothing anymore once the context ended", func(ctx SpecContext) {
		sub := subscribe(updates.Scene())
		ended, cancel := context.WithCancel(ctx)
		cancel()

		for range 100 { // Whatever comes first, a change or the end
			service.SceneChanged(ctx, appscenes.LiveChange{})
			_, err := sub.Next(ended)
			Expect(err).To(MatchError(context.Canceled))
		}
	})

	It("ends the subscriptions to a journal when its readers change", func(ctx SpecContext) {
		journal, both, other := subscribe(updates.Journal("a")), subscribe(updates.Scene(), updates.Journal("a")), subscribe(updates.Scene(), updates.Journal("b"))
		service.JournalChanged(ctx, "a")

		service.JournalReadersChanged(ctx, "a")
		service.JournalReadersChanged(ctx, "a") // Already ended

		for _, sub := range []*updates.Subscription{journal, both} {
			_, err := sub.Next(ctx)
			Expect(err).To(MatchError(updates.ErrEnded))
		}
		service.SceneChanged(ctx, appscenes.LiveChange{})
		Expect(next(ctx, other)).To(HaveLen(1))
	})

	It("ends every subscription on shutdown, and takes no new ones", func(ctx SpecContext) {
		sub := subscribe(updates.Scene())
		ended := make(chan error, 1)
		go func() {
			_, err := sub.Next(ctx)
			ended <- err
		}()

		Expect(service.BeforeShutdown(ctx)).To(Succeed())

		Eventually(ended).Should(Receive(MatchError(updates.ErrEnded)))
		_, err := service.Subscribe(updates.Scene())
		Expect(err).To(MatchError(updates.ErrShuttingDown))
	})
})
