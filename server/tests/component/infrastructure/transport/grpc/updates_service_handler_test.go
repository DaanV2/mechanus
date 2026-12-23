package grpc_test

import (
	"context"
	"net/http/httptest"
	"time"

	"connectrpc.com/connect"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/application/services/updates"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/grpc"
	updatesv1 "github.com/DaanV2/mechanus/server/proto/updates/v1"
	"github.com/DaanV2/mechanus/server/proto/updates/v1/updatesv1connect"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

// following is the page's side of an open UpdateService.Subscribe stream.
type following struct {
	cancel   context.CancelFunc
	messages chan []string // The topics that changed
	result   chan error    // How it ended
}

var _ = Describe("UpdateService", func() {
	const openStreams = "mechanus.update.streams"

	var (
		env             *authEnv
		service         *updates.Service
		client          updatesv1connect.UpdateServiceClient
		campaign        *models.Campaign
		member          *models.User
		checkInterval   time.Duration
		keepAlive       time.Duration
		sceneTopic      = &updatesv1.Topic{Topic: &updatesv1.Topic_Scene{Scene: &updatesv1.SceneTopic{}}}
		journal, others *updatesv1.Topic
	)

	journalOf := func(campaignID string) *updatesv1.Topic {
		return &updatesv1.Topic{Topic: &updatesv1.Topic_Journal{Journal: &updatesv1.JournalTopic{CampaignId: campaignID}}}
	}
	start := func() {
		handler := grpc.NewUpdateServiceHandler(service, authentication.NewSessionWatcher(env.jwts, checkInterval),
			grpc.NewCampaignServiceHandler(env.campaigns, env.users), keepAlive)
		_, route := updatesv1connect.NewUpdateServiceHandler(handler, connect.WithInterceptors(grpc.NewAuthenticator(env.jwts), &grpc.LoggingInterceptor{}))
		server := httptest.NewServer(route)
		DeferCleanup(server.Close)
		client = updatesv1connect.NewUpdateServiceClient(server.Client(), server.URL)
	}

	BeforeEach(func(ctx SpecContext) {
		env = newAuthEnv(ctx)
		service = updates.NewService(10 * time.Millisecond)
		checkInterval, keepAlive = time.Minute, time.Minute
		env.campaigns.OnMembersChange(service.JournalReadersChanged)
		env.campaigns.OnDelete(service.JournalReadersChanged)

		owner := env.createUser(ctx, "password", roles.User.String())
		member = env.createUser(ctx, "password", roles.User.String())
		campaign = &models.Campaign{Name: "Fellowship"}
		other := &models.Campaign{Name: "Other"}
		Expect(env.campaigns.CreateWithUser(ctx, campaign, owner)).To(Succeed())
		Expect(env.campaigns.CreateWithUser(ctx, other, owner)).To(Succeed())
		Expect(env.campaigns.AddUsers(ctx, campaign, member)).To(Succeed())
		journal, others = journalOf(campaign.ID), journalOf(other.ID)
		start()
	})

	tokenOf := func(ctx context.Context, user *models.User) string {
		GinkgoHelper()
		tokens, err := env.jwts.CreateSession(ctx, user, authentication.GrantPassword)
		Expect(err).ToNot(HaveOccurred())

		return tokens.Access
	}
	gm := func(ctx context.Context) string {
		return tokenOf(ctx, env.createUser(ctx, "password", roles.GM.String()))
	}

	// follow opens a stream, that stays open until it is ended or the spec is done
	follow := func(ctx context.Context, token string, topics ...*updatesv1.Topic) *following {
		GinkgoHelper()
		streamCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
		DeferCleanup(cancel)
		req := connect.NewRequest(&updatesv1.SubscribeRequest{Topics: topics})
		if token != "" {
			req.Header().Set("Authorization", "Bearer "+token)
		}

		f := &following{cancel: cancel, messages: make(chan []string, 100), result: make(chan error, 1)}
		go func() {
			stream, err := client.Subscribe(streamCtx, req)
			if err != nil {
				f.result <- err

				return
			}
			for stream.Receive() {
				changed := []string{}
				for _, topic := range stream.Msg().GetChanged() {
					if id := topic.GetJournal().GetCampaignId(); id != "" {
						changed = append(changed, "journal:"+id)
					} else {
						changed = append(changed, "scene")
					}
				}
				f.messages <- changed
			}
			f.result <- stream.Err()
		}()

		return f
	}
	opened := func(f *following) *following {
		GinkgoHelper()
		Eventually(f.messages).Should(Receive(BeEmpty()), "the first message confirms the subscription")

		return f
	}
	refusal := func(f *following) error {
		GinkgoHelper()
		var err error
		Eventually(f.result).Should(Receive(&err))
		Expect(f.messages).ToNot(Receive())

		return err
	}

	It("tells a GM about the scene and any journal, a member about the journal of their campaign", func(ctx SpecContext) {
		asGM := opened(follow(ctx, gm(ctx), sceneTopic, journal, others))
		asMember := opened(follow(ctx, tokenOf(ctx, member), journal))

		service.SceneChanged(ctx, scenes.LiveChange{CampaignID: campaign.ID})
		Eventually(asGM.messages).Should(Receive(Equal([]string{"scene"})))
		service.JournalChanged(ctx, campaign.ID)
		Eventually(asGM.messages).Should(Receive(Equal([]string{"journal:" + campaign.ID})))
		Eventually(asMember.messages).Should(Receive(Equal([]string{"journal:" + campaign.ID})))
		Consistently(asMember.messages, "50ms").ShouldNot(Receive())
	})

	It("refuses all when one of the topics may not be read, as the read itself does", func(ctx SpecContext) {
		outsider := tokenOf(ctx, env.createUser(ctx, "password", roles.User.String()))
		asMember := tokenOf(ctx, member)

		Expect(refusal(follow(ctx, "", journal))).To(HaveConnectCode(connect.CodeUnauthenticated))
		Expect(refusal(follow(ctx, "", sceneTopic))).To(HaveConnectCode(connect.CodeUnauthenticated))
		Expect(refusal(follow(ctx, "not.a.jwt", journal))).To(HaveConnectCode(connect.CodeUnauthenticated))
		Expect(refusal(follow(ctx, outsider, journal))).To(HaveConnectCode(connect.CodeNotFound))
		Expect(refusal(follow(ctx, outsider, sceneTopic))).To(HaveConnectCode(connect.CodePermissionDenied))
		Expect(refusal(follow(ctx, asMember, journal, sceneTopic))).To(HaveConnectCode(connect.CodePermissionDenied))
		Expect(refusal(follow(ctx, asMember, journal, others))).To(HaveConnectCode(connect.CodeNotFound))
		Expect(refusal(follow(ctx, gm(ctx), journalOf("gone")))).To(HaveConnectCode(connect.CodeNotFound))
	})

	It("refuses a request that makes no sense", func(ctx SpecContext) {
		token := gm(ctx)
		many := make([]*updatesv1.Topic, 17)
		for i := range many {
			many[i] = sceneTopic
		}

		for _, topics := range [][]*updatesv1.Topic{nil, many, {{}}, {journalOf("")}} {
			Expect(refusal(follow(ctx, token, topics...))).To(HaveConnectCode(connect.CodeInvalidArgument))
		}
	})

	It("ends the stream of a removed member, who can't come back", func(ctx SpecContext) {
		token := tokenOf(ctx, member)
		f := opened(follow(ctx, token, journal))

		Expect(env.campaigns.RemoveUser(ctx, campaign, member)).To(Succeed())
		service.JournalChanged(ctx, campaign.ID)

		Eventually(f.result).Should(Receive(BeNil()))
		Expect(f.messages).ToNot(Receive())
		Expect(refusal(follow(ctx, token, journal))).To(HaveConnectCode(connect.CodeNotFound))
	})

	It("ends the streams of a deleted campaign", func(ctx SpecContext) {
		token := gm(ctx)
		f, other := opened(follow(ctx, token, journal, sceneTopic)), opened(follow(ctx, token, others, sceneTopic))

		Expect(env.campaigns.Delete(ctx, campaign.ID)).To(Succeed())

		Eventually(f.result).Should(Receive(BeNil()))
		Expect(refusal(follow(ctx, token, journal))).To(HaveConnectCode(connect.CodeNotFound))
		Consistently(other.result, "50ms").ShouldNot(Receive())
	})

	It("ends the stream when the session is revoked", func(ctx SpecContext) {
		checkInterval = 30 * time.Millisecond
		start()
		token := gm(ctx)
		f := opened(follow(ctx, token, sceneTopic))
		Consistently(f.result, "100ms").ShouldNot(Receive())

		revoked, err := env.jtis.Revoke(ctx, env.claims(ctx, token).ID)
		Expect(err).ToNot(HaveOccurred())
		Expect(revoked).To(BeTrue())

		Eventually(f.result).Should(Receive(BeNil()))
		service.SceneChanged(ctx, scenes.LiveChange{})
		Expect(f.messages).ToNot(Receive())
		Expect(refusal(follow(ctx, token, sceneTopic))).To(HaveConnectCode(connect.CodeUnauthenticated))
	})

	It("ends the stream when the token expires, the same session goes on with a new one", func(ctx SpecContext) {
		user := env.createUser(ctx, "password", roles.GM.String())
		options := *env.jwts.Options()
		short := options
		short.TokenDuration = 1500 * time.Millisecond // A token's times are in whole seconds
		env.jwts.WithOptions(short)
		tokens, err := env.jwts.CreateSession(ctx, user, authentication.GrantPassword)
		Expect(err).ToNot(HaveOccurred())
		env.jwts.WithOptions(options)

		f := opened(follow(ctx, tokens.Access, sceneTopic))
		Eventually(f.result, 5*time.Second).Should(Receive(BeNil()))

		tokens, err = env.jwts.RefreshSession(ctx, user, tokens.JTI)
		Expect(err).ToNot(HaveOccurred())
		opened(follow(ctx, tokens.Access, sceneTopic))
	})

	It("ends the streams on shutdown, and says so to who comes after", func(ctx SpecContext) {
		token := gm(ctx)
		f := opened(follow(ctx, token, sceneTopic))

		Expect(service.BeforeShutdown(ctx)).To(Succeed())

		Eventually(f.result).Should(Receive(BeNil()))
		Expect(refusal(follow(ctx, token, sceneTopic))).To(HaveConnectCode(connect.CodeUnavailable))
	})

	It("sends an empty message when nothing changes for a while", func(ctx SpecContext) {
		keepAlive = 30 * time.Millisecond
		start()
		f := opened(follow(ctx, gm(ctx), sceneTopic))

		for range 3 {
			Eventually(f.messages).Should(Receive(BeEmpty()))
		}
		Expect(f.result).ToNot(Receive())
	})

	It("counts the open streams, not the refused ones", func(ctx SpecContext) {
		open := func() int64 { return metrics.Sum(ctx, openStreams) }
		// Those of other specs end on their own time
		Eventually(open).Should(BeZero())

		f := opened(follow(ctx, gm(ctx), sceneTopic))
		Expect(refusal(follow(ctx, "", sceneTopic))).To(HaveOccurred())
		Expect(open()).To(BeEquivalentTo(1))

		f.cancel()
		Eventually(open).Should(BeZero())
	})

	It("gives every signal a trace of its own, with the topics", func(ctx SpecContext) {
		spans.Reset()
		f := opened(follow(ctx, gm(ctx), sceneTopic, journal))
		service.JournalChanged(ctx, campaign.ID)
		Eventually(f.messages).Should(Receive(HaveLen(1)))

		Eventually(spans.GetSpans).Should(ContainElement(And(
			HaveField("Name", "updates.Signal"),
			HaveField("Parent.IsValid()", BeFalse()),
			WithTransform(func(s tracetest.SpanStub) []attribute.KeyValue { return s.Attributes },
				ConsistOf(attribute.StringSlice("update.topics", []string{"journal:" + campaign.ID}))),
		)))
	})
})
