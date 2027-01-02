package websocket_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	cwebsocket "github.com/coder/websocket"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"google.golang.org/protobuf/proto"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/application/services/audit"
	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/application/services/eventapi"
	"github.com/DaanV2/mechanus/server/application/services/journals"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/application/services/updates"
	"github.com/DaanV2/mechanus/server/application/services/users"
	"github.com/DaanV2/mechanus/server/components"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/auditlog"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/keyvalue"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/scenestore"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/grpc"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/websocket"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xos"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	pagesv1 "github.com/DaanV2/mechanus/server/proto/pages/v1"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
)

// openPage is the page's side of a connection.
type openPage struct {
	conn *cwebsocket.Conn
	// messages holds what the server sent: "following", "still there", "refused <code>" or the topics that changed
	messages chan string
	closed   chan cwebsocket.StatusCode
}

var _ = Describe("PagesHandler", func() {
	const openPages = "mechanus.page.connections"

	var (
		jtis              *authentication.JTIService
		jwts              *authentication.JWTService
		userService       *users.Service
		campaignService   *campaigns.Service
		journalService    *journals.Service
		sceneService      *appscenes.SceneService
		service           *updates.Service
		server            *httptest.Server
		campaign          *models.Campaign
		member, another   *models.User
		checkInterval     time.Duration
		keepAlive         time.Duration
		sceneTopic        = &pagesv1.Topic{Topic: &pagesv1.Topic_Scene{Scene: &pagesv1.SceneTopic{}}}
		journal, others   *pagesv1.Topic
		journalOf         func(campaignID string) *pagesv1.Topic
		notFound          = "refused REFUSAL_CODE_NOT_FOUND"
		permissionDenied  = "refused REFUSAL_CODE_PERMISSION_DENIED"
		invalidArgument   = "refused REFUSAL_CODE_INVALID_ARGUMENT"
		changedInCampaign string
	)

	journalOf = func(campaignID string) *pagesv1.Topic {
		return &pagesv1.Topic{Topic: &pagesv1.Topic_Journal{Journal: &pagesv1.JournalTopic{CampaignId: campaignID}}}
	}
	start := func() {
		pages := websocket.NewPagesHandler(service, authentication.NewIdentityResolver(jwts),
			authentication.NewSessionWatcher(jwts, checkInterval), grpc.NewCampaignServiceHandler(campaignService, userService), keepAlive)
		server = httptest.NewServer(websocket.NewWebsocketRouter(&websocket.WebsocketHandler{}, pages, &websocket.EventsHandler{}))
		DeferCleanup(server.Close)
	}
	createUser := func(ctx context.Context, role roles.Role) *models.User {
		GinkgoHelper()
		user := &models.User{Username: "user_" + util_test.CreateUserID(), Roles: []string{role.String()}}
		Expect(userService.Create(ctx, user, []byte("password"))).To(Succeed())

		return user
	}

	BeforeEach(func(ctx SpecContext) {
		db := util_test.CreateDatabase(ctx)
		keys, err := authentication.NewKeyManager(keyvalue.DBStorage[*authentication.KeyData](db))
		Expect(err).ToNot(HaveOccurred())
		jtis = authentication.NewJTIService(db)
		jwts = authentication.NewJWTService(jtis, keys)
		userService = users.NewService(repositories.NewUserRepository(db), nil)
		bus := appevents.NewEventBus()
		campaignService = campaigns.NewService(repositories.NewCampaignRepository(db), bus.Campaigns)
		service = updates.NewService(10 * time.Millisecond)
		journalService = journals.NewService(repositories.NewJournalRepository(db), repositories.NewUserRepository(db), bus.Journals)
		configs, _ := util_test.CreateConfigStore(ctx, devices.NewRoom(scenestore.RoomID, "Living room"),
			&scenes.Config{ID: "cave", Entities: []scenes.Entity{{ID: "hero", Kind: scenes.EntityPlayer}}})
		states, err := scenestore.NewDBStateStore(db)
		Expect(err).ToNot(HaveOccurred())
		sceneService = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configs,
			States:     states,
			Sessions:   appscenes.NewSessionHandler(states, bus.Sessions),
			Events:     bus.Scenes,
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(configs, nil),
		})
		autosaver := appscenes.NewAutosaver(sceneService, appscenes.DefaultSaveDelay)
		DeferCleanup(autosaver.BeforeShutdown)
		components.ConnectEvents(bus, service, sceneService, autosaver, eventapi.NewHub(), audit.NewLog(auditlog.NewWriter(GinkgoT().TempDir(), auditlog.MaxFileSize)))
		checkInterval, keepAlive = time.Minute, time.Minute

		owner := createUser(ctx, roles.User)
		member, another = createUser(ctx, roles.User), createUser(ctx, roles.User)
		campaign = &models.Campaign{Name: "Fellowship"}
		other := &models.Campaign{Name: "Other"}
		Expect(campaignService.CreateWithUser(ctx, campaign, owner)).To(Succeed())
		Expect(campaignService.CreateWithUser(ctx, other, owner)).To(Succeed())
		Expect(campaignService.AddUsers(ctx, campaign, member)).To(Succeed())
		Expect(campaignService.AddUsers(ctx, campaign, another)).To(Succeed())
		journal, others = journalOf(campaign.ID), journalOf(other.ID)
		changedInCampaign = "journal:" + campaign.ID
		start()
	})

	tokenOf := func(ctx context.Context, user *models.User) string {
		GinkgoHelper()
		tokens, err := jwts.CreateSession(ctx, user, authentication.GrantPassword)
		Expect(err).ToNot(HaveOccurred())

		return tokens.Access
	}
	gm := func(ctx context.Context) string {
		GinkgoHelper()

		return tokenOf(ctx, createUser(ctx, roles.GM))
	}

	dial := func(ctx context.Context, headers http.Header) (*cwebsocket.Conn, error) {
		conn, resp, err := cwebsocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+"/api/v1/pages/conn", &cwebsocket.DialOptions{HTTPHeader: headers}) //nolint:bodyclose // closed by xos.CloseOrReport
		if resp != nil && resp.Body != nil {
			defer xos.CloseOrReport(resp.Body, nil)
		}
		if conn != nil {
			DeferCleanup(func() { _ = conn.CloseNow() })
		}

		return conn, err
	}
	bearer := func(token string) http.Header {
		return http.Header{"Authorization": {"Bearer " + token}}
	}

	open := func(ctx context.Context, token string) *openPage {
		GinkgoHelper()
		conn, err := dial(ctx, bearer(token))
		Expect(err).ToNot(HaveOccurred())

		p := &openPage{conn: conn, messages: make(chan string, 100), closed: make(chan cwebsocket.StatusCode, 1)}
		go func() {
			for {
				_, data, err := conn.Read(context.WithoutCancel(ctx))
				if err != nil {
					p.closed <- cwebsocket.CloseStatus(err)

					return
				}
				p.messages <- describe(data)
			}
		}()

		return p
	}
	ask := func(ctx context.Context, p *openPage, topics ...*pagesv1.Topic) {
		GinkgoHelper()
		data, err := proto.Marshal(&pagesv1.ClientMessage{Action: &pagesv1.ClientMessage_Follow{Follow: &pagesv1.Follow{Topics: topics}}})
		Expect(err).ToNot(HaveOccurred())
		Expect(p.conn.Write(ctx, cwebsocket.MessageBinary, data)).To(Succeed())
	}
	following := func(ctx context.Context, token string, topics ...*pagesv1.Topic) *openPage {
		GinkgoHelper()
		p := open(ctx, token)
		ask(ctx, p, topics...)
		Eventually(p.messages).Should(Receive(Equal("following")))

		return p
	}
	answer := func(ctx context.Context, token string, topics ...*pagesv1.Topic) string {
		GinkgoHelper()
		p := open(ctx, token)
		ask(ctx, p, topics...)
		var message string
		Eventually(p.messages).Should(Receive(&message))

		return message
	}

	It("tells a GM about the scene and any journal, a member about the journal of their campaign", func(ctx SpecContext) {
		asGM := following(ctx, gm(ctx), sceneTopic, journal, others)
		asMember := following(ctx, tokenOf(ctx, member), journal)

		service.SceneChanged(ctx, appevents.LiveChange{CampaignID: campaign.ID})
		Eventually(asGM.messages).Should(Receive(Equal("scene")))
		service.JournalChanged(ctx, campaign.ID)
		Eventually(asGM.messages).Should(Receive(Equal(changedInCampaign)))
		Eventually(asMember.messages).Should(Receive(Equal(changedInCampaign)))
		Consistently(asMember.messages, "50ms").ShouldNot(Receive())
	})

	It("hears over the event bus what the services change", func(ctx SpecContext) {
		p := following(ctx, gm(ctx), sceneTopic, journal)

		By("switching campaign")
		_, err := sceneService.SwitchCampaign(ctx, campaign.ID)
		Expect(err).ToNot(HaveOccurred())
		Eventually(p.messages).Should(Receive(Equal("scene")))

		By("activating a scene")
		_, err = sceneService.Activate(ctx, "cave", "")
		Expect(err).ToNot(HaveOccurred())
		Eventually(p.messages).Should(Receive(Equal("scene")))

		By("moving a token, which no page shows")
		_, err = sceneService.MoveEntity(ctx, "hero", vectors.Vector2D{X: 1, Y: 1})
		Expect(err).ToNot(HaveOccurred())
		Consistently(p.messages, "50ms").ShouldNot(Receive())

		By("changing the journal")
		entry := &models.JournalEntry{CampaignID: campaign.ID, Title: "Quest"}
		Expect(journalService.CreateEntry(ctx, entry)).To(Succeed())
		Eventually(p.messages).Should(Receive(Equal(changedInCampaign)))
		Expect(journalService.CreateNote(ctx, entry, &models.JournalNote{AuthorID: member.ID, Text: "note"})).To(Succeed())
		Eventually(p.messages).Should(Receive(Equal(changedInCampaign)))
	})

	It("says nothing to a page that follows nothing", func(ctx SpecContext) {
		p := open(ctx, gm(ctx))

		service.SceneChanged(ctx, appevents.LiveChange{})
		Consistently(p.messages, "50ms").ShouldNot(Receive())
	})

	It("follows other topics instead when asked again", func(ctx SpecContext) {
		p := following(ctx, gm(ctx), sceneTopic)
		ask(ctx, p, journal)
		Eventually(p.messages).Should(Receive(Equal("following")))

		service.SceneChanged(ctx, appevents.LiveChange{})
		service.JournalChanged(ctx, campaign.ID)
		Eventually(p.messages).Should(Receive(Equal(changedInCampaign)))
		Consistently(p.messages, "50ms").ShouldNot(Receive())
	})

	It("refuses all when one of the topics may not be read, as the read itself does", func(ctx SpecContext) {
		outsider, asMember := tokenOf(ctx, createUser(ctx, roles.User)), tokenOf(ctx, member)

		Expect(answer(ctx, outsider, journal)).To(Equal(notFound))
		Expect(answer(ctx, outsider, sceneTopic)).To(Equal(permissionDenied))
		Expect(answer(ctx, asMember, journal, sceneTopic)).To(Equal(permissionDenied))
		Expect(answer(ctx, asMember, journal, others)).To(Equal(notFound))
		Expect(answer(ctx, gm(ctx), journalOf("gone"))).To(Equal(notFound))
	})

	It("follows nothing anymore once refused", func(ctx SpecContext) {
		p := following(ctx, tokenOf(ctx, member), journal)
		ask(ctx, p, journal, sceneTopic)
		Eventually(p.messages).Should(Receive(Equal(permissionDenied)))

		service.JournalChanged(ctx, campaign.ID)
		Consistently(p.messages, "50ms").ShouldNot(Receive())
	})

	It("only accepts signed-in users", func(ctx SpecContext) {
		device, err := jwts.CreateDeviceSession(ctx, "tv-1", "Table TV")
		Expect(err).ToNot(HaveOccurred())

		for status, headers := range map[string][]http.Header{
			"401": {{}, bearer("not.a.jwt")},
			"403": {{"Authorization": {authentication.DeviceTokenType + " " + device.Access}}},
		} {
			for _, header := range headers {
				_, err := dial(ctx, header)
				Expect(err).To(MatchError(ContainSubstring(status)))
			}
		}
	})

	DescribeTable("accepts pages of the same host, whatever the port",
		func(ctx SpecContext, origin string, accepted bool) {
			headers := bearer(gm(ctx))
			headers.Set("Origin", origin)

			_, err := dial(ctx, headers)
			if accepted {
				Expect(err).ToNot(HaveOccurred())
			} else {
				Expect(err).To(MatchError(ContainSubstring("403")))
			}
		},
		Entry("another port, as Vite", "http://127.0.0.1:5173", true),
		Entry("no port", "http://127.0.0.1", true),
		Entry("another site", "https://example.com", false),
		Entry("a site that starts the same", "http://127.0.0.1.example.com", false),
		Entry("another site on a port of it", "http://example.com:8080", false),
	)

	It("refuses topics that make no sense", func(ctx SpecContext) {
		token := gm(ctx)
		many := make([]*pagesv1.Topic, 17)
		for i := range many {
			many[i] = sceneTopic
		}

		for _, topics := range [][]*pagesv1.Topic{nil, many, {{}}, {journalOf("")}} {
			Expect(answer(ctx, token, topics...)).To(Equal(invalidArgument))
		}
	})

	It("closes the connection over a message it can't read", func(ctx SpecContext) {
		token := gm(ctx)
		text, garbage := open(ctx, token), open(ctx, token)

		Expect(text.conn.Write(ctx, cwebsocket.MessageText, []byte("hi"))).To(Succeed())
		Eventually(text.closed).Should(Receive(Equal(cwebsocket.StatusUnsupportedData)))
		Expect(garbage.conn.Write(ctx, cwebsocket.MessageBinary, []byte{0xff})).To(Succeed())
		Eventually(garbage.closed).Should(Receive(Equal(cwebsocket.StatusInvalidFramePayloadData)))
	})

	It("refuses a member once removed, the others go on", func(ctx SpecContext) {
		token := tokenOf(ctx, member)
		removed, stays := following(ctx, token, journal), following(ctx, tokenOf(ctx, another), journal)

		Expect(campaignService.RemoveUser(ctx, campaign, member)).To(Succeed())
		Eventually(removed.messages).Should(Receive(Equal(notFound)))
		Eventually(stays.messages).Should(Receive(Equal("following")))

		service.JournalChanged(ctx, campaign.ID)
		Eventually(stays.messages).Should(Receive(Equal(changedInCampaign)))
		Expect(removed.messages).ToNot(Receive())
		Expect(answer(ctx, token, journal)).To(Equal(notFound))
	})

	It("refuses who followed a campaign that is deleted", func(ctx SpecContext) {
		token := gm(ctx)
		p, other := following(ctx, token, journal, sceneTopic), following(ctx, token, others, sceneTopic)

		Expect(campaignService.Delete(ctx, campaign.ID)).To(Succeed())

		Eventually(p.messages).Should(Receive(Equal(notFound)))
		Consistently(other.messages, "50ms").ShouldNot(Receive())
	})

	It("closes the connection when the session is revoked", func(ctx SpecContext) {
		checkInterval = 30 * time.Millisecond
		start()
		token := gm(ctx)
		p := following(ctx, token, sceneTopic)
		Consistently(p.closed, "100ms").ShouldNot(Receive())

		revokeSession(ctx, jwts, jtis, token)

		Eventually(p.closed).Should(Receive(Equal(cwebsocket.StatusPolicyViolation)))
		_, err := dial(ctx, bearer(token))
		Expect(err).To(MatchError(ContainSubstring("401")))
	})

	It("closes the connection when the token expires, the same session goes on with a new one", func(ctx SpecContext) {
		user := createUser(ctx, roles.GM)
		options := *jwts.Options()
		short := options
		short.TokenDuration = 1500 * time.Millisecond // A token's times are in whole seconds
		jwts.WithOptions(short)
		tokens, err := jwts.CreateSession(ctx, user, authentication.GrantPassword)
		Expect(err).ToNot(HaveOccurred())
		jwts.WithOptions(options)

		p := following(ctx, tokens.Access, sceneTopic)
		Eventually(p.closed, 5*time.Second).Should(Receive(Equal(cwebsocket.StatusPolicyViolation)))

		tokens, err = jwts.RefreshSession(ctx, user, tokens.JTI)
		Expect(err).ToNot(HaveOccurred())
		following(ctx, tokens.Access, sceneTopic)
	})

	It("closes the connections on shutdown, also of who comes after", func(ctx SpecContext) {
		token := gm(ctx)
		p := following(ctx, token, sceneTopic)

		Expect(service.BeforeShutdown(ctx)).To(Succeed())
		Eventually(p.closed).Should(Receive(Equal(cwebsocket.StatusGoingAway)))

		late := open(ctx, token)
		ask(ctx, late, sceneTopic)
		Eventually(late.closed).Should(Receive(Equal(cwebsocket.StatusGoingAway)))
	})

	It("says it is still there when nothing changes for a while", func(ctx SpecContext) {
		keepAlive = 30 * time.Millisecond
		start()
		p := following(ctx, gm(ctx), sceneTopic)

		for range 3 {
			Eventually(p.messages).Should(Receive(Equal("still there")))
		}
		Expect(p.closed).ToNot(Receive())
	})

	It("counts the open pages, not the refused connections", func(ctx SpecContext) {
		count := func() int64 { return metrics.Sum(ctx, openPages) }
		// Those of other specs end on their own time
		Eventually(count).Should(BeZero())

		p := following(ctx, gm(ctx), sceneTopic)
		_, err := dial(ctx, http.Header{})
		Expect(err).To(HaveOccurred())
		Expect(count()).To(BeEquivalentTo(1))

		Expect(p.conn.CloseNow()).To(Succeed())
		Eventually(count).Should(BeZero())
	})

	It("gives every request and signal a trace of its own, with the topics", func(ctx SpecContext) {
		spans.Reset()
		p := following(ctx, gm(ctx), sceneTopic, journal)
		service.JournalChanged(ctx, campaign.ID)
		Eventually(p.messages).Should(Receive(Equal(changedInCampaign)))
		Expect(answer(ctx, tokenOf(ctx, member), sceneTopic)).To(Equal(permissionDenied))

		root := func(name string, attributes ...attribute.KeyValue) OmegaMatcher {
			return And(HaveField("Name", name), HaveField("Parent.IsValid()", BeFalse()),
				WithTransform(func(s tracetest.SpanStub) []attribute.KeyValue { return s.Attributes }, ContainElements(attributes)))
		}
		Eventually(spans.GetSpans).Should(ContainElements(
			root("pages.Follow", attribute.StringSlice("update.topics", []string{"scene", changedInCampaign})),
			root("pages.Follow", attribute.Bool("pages.refused", true), attribute.String("user.id", member.ID)),
			root("updates.Signal", attribute.StringSlice("update.topics", []string{changedInCampaign})),
		))
	})
})

// describe returns what a message of the server says, see [openPage].
func describe(data []byte) string {
	var msg pagesv1.ServerMessage
	if err := proto.Unmarshal(data, &msg); err != nil {
		return err.Error()
	}

	switch v := msg.GetAction().(type) {
	case *pagesv1.ServerMessage_Following:
		return "following"
	case *pagesv1.ServerMessage_StillThere:
		return "still there"
	case *pagesv1.ServerMessage_Refused:
		return "refused " + v.Refused.GetCode().String()
	case *pagesv1.ServerMessage_Changed:
		names := []string{}
		for _, topic := range v.Changed.GetTopics() {
			if id := topic.GetJournal().GetCampaignId(); id != "" {
				names = append(names, "journal:"+id)
			} else {
				names = append(names, "scene")
			}
		}

		return strings.Join(names, " ")
	}

	return "unknown"
}
