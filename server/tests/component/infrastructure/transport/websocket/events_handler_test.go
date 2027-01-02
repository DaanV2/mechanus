package websocket_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"time"

	cwebsocket "github.com/coder/websocket"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/application/services/audit"
	"github.com/DaanV2/mechanus/server/application/services/eventapi"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/application/services/updates"
	"github.com/DaanV2/mechanus/server/components"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/auditlog"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/keyvalue"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/scenestore"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/websocket"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
)

var _ = Describe("EventsHandler", func() {
	var (
		auditDir string
		jwts     *authentication.JWTService
		jtis     *authentication.JTIService
		tokens   *eventapi.Tokens
		bus      *appevents.EventBus
		session  *appscenes.SessionHandler
		scene    *appscenes.SceneService
		server   *httptest.Server
	)

	BeforeEach(func(ctx SpecContext) {
		auditDir = GinkgoT().TempDir()
		db := util_test.CreateDatabase(ctx)
		keys, err := authentication.NewKeyManager(keyvalue.DBStorage[*authentication.KeyData](db))
		Expect(err).ToNot(HaveOccurred())
		jtis = authentication.NewJTIService(db)
		jwts = authentication.NewJWTService(jtis, keys)
		bus = appevents.NewEventBus()
		configs, _ := util_test.CreateConfigStore(ctx, devices.NewRoom(scenestore.RoomID, "Living room"),
			&scenes.Config{ID: "cave", Variants: []scenes.Variant{{ID: "night"}}})
		states, err := scenestore.NewDBStateStore(db)
		Expect(err).ToNot(HaveOccurred())
		session = appscenes.NewSessionHandler(states, bus.Sessions)
		scene = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configs,
			States:     states,
			Sessions:   session,
			Events:     bus.Scenes,
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(configs, nil),
		})
		autosaver := appscenes.NewAutosaver(scene, appscenes.DefaultSaveDelay)
		DeferCleanup(autosaver.BeforeShutdown)
		hub := eventapi.NewHub()
		tokens = eventapi.NewTokens(repositories.NewAPITokenRepository(db), jwts, jtis, hub)
		components.ConnectEvents(bus, updates.NewService(time.Millisecond), scene, autosaver, hub, audit.NewLog(auditlog.NewWriter(auditDir, auditlog.MaxFileSize)))

		handler := websocket.NewEventsHandler(tokens, hub, authentication.NewSessionWatcher(jwts, time.Minute), scene,
			eventapi.NewMessages(bus.Messages, session), time.Minute)
		server = httptest.NewServer(websocket.NewWebsocketRouter(&websocket.WebsocketHandler{}, &websocket.PagesHandler{}, handler))
		DeferCleanup(server.Close)
	})

	create := func(ctx context.Context, scopes ...string) (eventapi.Token, string) {
		GinkgoHelper()
		token, credential, err := tokens.Create(ctx, "fog machine", scopes, time.Now().Add(time.Hour), "admin")
		Expect(err).ToNot(HaveOccurred())

		return token, credential
	}
	dial := func(ctx context.Context, header http.Header) (*cwebsocket.Conn, *http.Response, error) {
		url := "ws" + strings.TrimPrefix(server.URL, "http") + "/api/v1/events/test"

		return cwebsocket.Dial(ctx, url, &cwebsocket.DialOptions{HTTPHeader: header})
	}
	bearer := func(credential string) http.Header {
		return http.Header{"Authorization": []string{"Bearer " + credential}}
	}
	read := func(ctx context.Context, conn *cwebsocket.Conn) string {
		GinkgoHelper()
		_, data, err := conn.Read(ctx)
		Expect(err).ToNot(HaveOccurred())

		return string(data)
	}
	connect := func(ctx context.Context, credential string) *cwebsocket.Conn {
		GinkgoHelper()
		conn, _, err := dial(ctx, bearer(credential)) //nolint:bodyclose // The body of a switched connection is the connection
		Expect(err).ToNot(HaveOccurred())
		DeferCleanup(func() { _ = conn.CloseNow() })
		Expect(read(ctx, conn)).To(ContainSubstring(`"type":"ready"`))

		return conn
	}
	write := func(ctx context.Context, conn *cwebsocket.Conn, message string) {
		GinkgoHelper()
		Expect(conn.Write(ctx, cwebsocket.MessageText, []byte(message))).To(Succeed())
	}

	Describe("connecting", func() {
		It("refuses without a token, and with a user token", func(ctx SpecContext) {
			userToken, err := jwts.Create(ctx, util_test.CreateGM(), authentication.GrantPassword, authentication.ScopeAll)
			Expect(err).ToNot(HaveOccurred())

			for _, header := range []http.Header{{}, bearer(userToken), {"Cookie": []string{authentication.AccessTokenCookie + "=Bearer%20" + userToken}}} {
				_, resp, err := dial(ctx, header) //nolint:bodyclose // The dialer closes it
				Expect(err).To(HaveOccurred())
				Expect(resp.StatusCode).To(Equal(http.StatusUnauthorized))
			}
		})

		It("ignores an api token in a cookie, and accepts any origin", func(ctx SpecContext) {
			_, credential := create(ctx, "*:events")

			_, resp, err := dial(ctx, http.Header{"Cookie": []string{authentication.AccessTokenCookie + "=Bearer%20" + credential}}) //nolint:bodyclose // The dialer closes it
			Expect(err).To(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusUnauthorized))

			header := bearer(credential)
			header.Set("Origin", "http://overlay.example")
			conn, _, err := dial(ctx, header) //nolint:bodyclose // The dialer closes it
			Expect(err).ToNot(HaveOccurred())
			Expect(conn.CloseNow()).To(Succeed())
		})

		It("refuses a token that passes as neither a user nor a device", func(ctx SpecContext) {
			_, credential := create(ctx, "*:events")
			identities := authentication.NewIdentityResolver(jwts)

			_, err := identities.Resolve(ctx, bearer(credential))
			Expect(err).To(MatchError(authentication.ErrInvalidCredential))
		})

		It("closes the connection and refuses new ones once revoked", func(ctx SpecContext) {
			token, credential := create(ctx, "*:events")
			conn := connect(ctx, credential)

			Expect(tokens.Revoke(ctx, token.ID, "admin")).To(Succeed())

			_, _, err := conn.Read(ctx)
			Expect(cwebsocket.CloseStatus(err)).To(Equal(cwebsocket.StatusPolicyViolation))
			_, resp, err := dial(ctx, bearer(credential)) //nolint:bodyclose // The dialer closes it
			Expect(err).To(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusUnauthorized))
		})
	})

	Describe("events", func() {
		It("sends only what the token may receive, a scene change as over MQTT", func(ctx SpecContext) {
			_, credential := create(ctx, "scenes:events")
			conn := connect(ctx, credential)
			_, err := scene.SwitchCampaign(ctx, "campaign")
			Expect(err).ToNot(HaveOccurred())

			bus.Journals.AfterChange.Call(ctx, "campaign") // Not of the token
			_, err = scene.Activate(ctx, "cave", "night")
			Expect(err).ToNot(HaveOccurred())

			var received []string
			Eventually(func() string {
				received = append(received, read(ctx, conn))

				return received[len(received)-1]
			}).Should(MatchJSON(`{"type":"scenes.changed","data":{"scene":"cave","variant":"night"}}`))
			Expect(received).ToNot(ContainElement(ContainSubstring("journals.")))
		})

		It("sends the other events with IDs only", func(ctx SpecContext) {
			_, credential := create(ctx, "*:events")
			conn := connect(ctx, credential)

			bus.Characters.AfterTokenChange.Call(ctx, "hero")

			var message map[string]any
			Expect(json.Unmarshal([]byte(read(ctx, conn)), &message)).To(Succeed())
			Expect(message).To(Equal(map[string]any{"type": "characters.token-changed", "data": map[string]any{"character": "hero"}}))
		})
	})

	Describe("commands", func() {
		activate := `{"type":"scenes.activate","id":"1","data":{"scene":"cave"}}`

		BeforeEach(func(ctx SpecContext) {
			_, err := scene.SwitchCampaign(ctx, "campaign")
			Expect(err).ToNot(HaveOccurred())
		})

		It("refuses what the token may not do", func(ctx SpecContext) {
			_, credential := create(ctx, "messages:execute")
			conn := connect(ctx, credential)

			write(ctx, conn, activate)

			Expect(read(ctx, conn)).To(And(ContainSubstring(`"code":"forbidden"`), ContainSubstring(`"id":"1"`)))
			Expect(scene.Active().IsZero()).To(BeTrue())
		})

		It("changes the scene with scenes:execute", func(ctx SpecContext) {
			_, credential := create(ctx, "scenes:execute")
			conn := connect(ctx, credential)

			write(ctx, conn, activate)

			Expect(read(ctx, conn)).To(MatchJSON(`{"type":"result","data":{"id":"1"}}`))
			Expect(scene.Active().SceneID).To(Equal("cave"))
		})

		It("records the token in the audit log as who changed the scene", func(ctx SpecContext) {
			token, credential := create(ctx, "scenes:execute")
			conn := connect(ctx, credential)

			write(ctx, conn, activate)
			Expect(read(ctx, conn)).To(ContainSubstring(`"type":"result"`))

			files, err := filepath.Glob(filepath.Join(auditDir, "campaign", "logs", "*.log"))
			Expect(err).ToNot(HaveOccurred())
			Expect(files).To(HaveLen(1))
			data, err := os.ReadFile(files[0]) //nolint:gosec // A folder of the test
			Expect(err).ToNot(HaveOccurred())
			Expect(string(data)).To(ContainSubstring(
				fmt.Sprintf(`"actor":{"id":%q,"name":"fog machine"},"action":"scene.activated","id":"cave"`, token.ID)))
		})

		It("tells what is wrong with a command", func(ctx SpecContext) {
			_, credential := create(ctx, "scenes:execute", "messages:execute")
			conn := connect(ctx, credential)

			for message, code := range map[string]string{
				`nonsense`:                 "invalid",
				`{"type":"scenes.delete"}`: "invalid",
				`{"type":"scenes.activate","data":{"scene":"nowhere"}}`: "not_found",
				`{"type":"scenes.set-variant","data":{}}`:               "failed_precondition",
				`{"type":"messages.send","data":{"text":" "}}`:          "invalid",
			} {
				write(ctx, conn, message)
				Expect(read(ctx, conn)).To(ContainSubstring(`"code":"`+code+`"`), message)
			}
		})

		It("sends a message to who receives messages", func(ctx SpecContext) {
			_, sender := create(ctx, "messages:execute")
			_, receiver := create(ctx, "messages:events")
			listening := connect(ctx, receiver)
			sending := connect(ctx, sender)

			write(ctx, sending, `{"type":"messages.send","data":{"text":"the chest was opened"}}`)

			Expect(read(ctx, listening)).To(And(ContainSubstring(`"sender":"fog machine"`), ContainSubstring("the chest was opened")))
		})
	})

	Describe("tokens", func() {
		It("have to expire within 2 years and have known scopes", func(ctx SpecContext) {
			for _, expiresAt := range []time.Time{{}, time.Now().Add(-time.Minute), time.Now().Add(eventapi.MaxTokenLifetime + time.Hour)} {
				_, _, err := tokens.Create(ctx, "prop", []string{"*:events"}, expiresAt, "admin")
				Expect(err).To(MatchError(eventapi.ErrExpiryInvalid))
			}
			_, _, err := tokens.Create(ctx, "prop", []string{"journals:execute"}, time.Now().Add(time.Hour), "admin")
			Expect(err).To(MatchError(eventapi.ErrScopeInvalid))
		})

		It("survive the cleanup of sessions", func(ctx SpecContext) {
			_, credential := create(ctx, "*:events")
			userToken, err := jwts.Create(ctx, util_test.CreateGM(), authentication.GrantPassword, authentication.ScopeAll)
			Expect(err).ToNot(HaveOccurred())

			// A negative age puts the cutoff in the future: every session counts as unused
			deleted, err := jtis.Cleanup(ctx, -time.Minute)
			Expect(err).ToNot(HaveOccurred())
			Expect(deleted).To(BeNumerically("==", 1))

			_, err = tokens.Authenticate(ctx, credential)
			Expect(err).ToNot(HaveOccurred())
			_, err = jwts.Validate(ctx, userToken)
			Expect(err).To(HaveOccurred())
		})
	})
})
