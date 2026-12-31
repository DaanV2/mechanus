package infrastructure_test

import (
	"context"
	"errors"
	"path/filepath"

	"connectrpc.com/connect"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/DaanV2/mechanus/server/application/services/integrations"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/components"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/connections"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/keyvalue"
	"github.com/DaanV2/mechanus/server/infrastructure/secrets"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/grpc"
	integrationsv1 "github.com/DaanV2/mechanus/server/proto/integrations/v1"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
)

// pretendBridges hands out a key once the button is pressed.
type pretendBridges struct {
	pressed bool
	asked   []string
}

func (p *pretendBridges) Discover(context.Context) ([]integrations.Bridge, error) {
	return []integrations.Bridge{{ID: "abc", Name: "Hue", Address: "192.168.1.20"}}, nil
}

func (p *pretendBridges) Pair(_ context.Context, address string) (string, error) {
	p.asked = append(p.asked, address)
	if !p.pressed {
		return "", integrations.ErrLinkButton
	}

	return "paired-key", nil
}

var _ = Describe("IntegrationServiceHandler", func() {
	// Nothing listens here, so connections are tried and fail without leaving the machine
	const bridge, broker = "127.0.0.1:1", "tcp://127.0.0.1:1"

	var (
		db      *persistence.DB
		box     *secrets.Box
		bridges *pretendBridges
		links   *connections.Manager
		service *integrations.Service
		handler *grpc.IntegrationServiceHandler
		as      func(roles.Role) func(context.Context) context.Context
	)

	start := func(ctx context.Context, server integrations.ServerConfig) {
		GinkgoHelper()
		hueStore, err := keyvalue.SecretDBStorage[*integrations.HueSettings](db, box).AppStorage()
		Expect(err).ToNot(HaveOccurred())
		mqttStore, err := keyvalue.SecretDBStorage[*integrations.MQTTSettings](db, box).AppStorage()
		Expect(err).ToNot(HaveOccurred())

		links = connections.NewManager("mechanus-test")
		service = integrations.NewService(server, hueStore, mqttStore, links, bridges)
		Expect(service.AfterInitialize(ctx)).To(Succeed())
		DeferCleanup(service.AfterShutDown)
		handler = grpc.NewIntegrationServiceHandler(service)
	}

	BeforeEach(func(ctx SpecContext) {
		db = util_test.CreateDatabase(ctx)
		var err error
		box, err = components.OpenSecrets(ctx, db, secrets.Config{
			Encryption:     true,
			DefaultKeyFile: filepath.Join(GinkgoT().TempDir(), secrets.KeyFileName),
		})
		Expect(err).ToNot(HaveOccurred())
		bridges = &pretendBridges{}
		as = func(role roles.Role) func(context.Context) context.Context {
			user := util_test.CreateUser()
			user.Roles = []string{role.String()}

			return withUser(user)
		}
	})

	list := func(ctx context.Context) map[string]*integrationsv1.Integration {
		GinkgoHelper()
		resp, err := handler.List(as(roles.Operator)(ctx), connect.NewRequest(&integrationsv1.ListIntegrationsRequest{}))
		Expect(err).ToNot(HaveOccurred())
		result := map[string]*integrationsv1.Integration{}
		for _, i := range resp.Msg.GetIntegrations() {
			result[i.GetId()] = i
		}

		return result
	}
	saveHue := func(ctx context.Context, address, key string) error {
		_, err := handler.SaveHue(as(roles.Operator)(ctx), connect.NewRequest(&integrationsv1.SaveHueRequest{Bridge: address, AppKey: key}))

		return err
	}
	saveMQTT := func(ctx context.Context, address, username, password string) error {
		_, err := handler.SaveMqtt(as(roles.Operator)(ctx), connect.NewRequest(&integrationsv1.SaveMqttRequest{
			Broker: address, Username: username, Password: password,
		}))

		return err
	}
	rows := func(ctx context.Context) []models.KeyValue {
		GinkgoHelper()
		var result []models.KeyValue
		Expect(db.WithContext(ctx).Find(&result).Error).To(Succeed())

		return result
	}
	storedKey := func(ctx context.Context) string {
		GinkgoHelper()
		store, err := keyvalue.SecretDBStorage[*integrations.HueSettings](db, box).AppStorage()
		Expect(err).ToNot(HaveOccurred())
		settings, err := store.Get(ctx, integrations.Hue)
		Expect(err).ToNot(HaveOccurred())

		return settings.AppKey
	}
	check := func(ctx context.Context, integration string) error {
		GinkgoHelper()
		for _, driver := range links.Drivers() {
			if driver.Integration() != integration {
				continue
			}
			checker, ok := driver.(interface {
				CheckDevice(ctx context.Context, device *devices.Device) error
			})
			Expect(ok).To(BeTrue())

			return checker.CheckDevice(ctx, &devices.Device{ID: "d", Config: map[string]string{"light": "color"}})
		}
		Fail("no driver for " + integration)

		return nil
	}

	DescribeTable("refuses anyone below operator",
		func(ctx SpecContext, role roles.Role) {
			start(ctx, integrations.ServerConfig{})
			userCtx := as(role)(ctx)

			_, listErr := handler.List(userCtx, connect.NewRequest(&integrationsv1.ListIntegrationsRequest{}))
			_, saveErr := handler.SaveHue(userCtx, connect.NewRequest(&integrationsv1.SaveHueRequest{Bridge: bridge, AppKey: "k"}))
			_, mqttErr := handler.SaveMqtt(userCtx, connect.NewRequest(&integrationsv1.SaveMqttRequest{Broker: broker}))
			_, removeErr := handler.Remove(userCtx, connect.NewRequest(&integrationsv1.RemoveIntegrationRequest{Id: "hue"}))
			_, findErr := handler.DiscoverHueBridges(userCtx, connect.NewRequest(&integrationsv1.DiscoverHueBridgesRequest{}))
			_, pairErr := handler.PairHue(userCtx, connect.NewRequest(&integrationsv1.PairHueRequest{Bridge: bridge}))

			for _, err := range []error{listErr, saveErr, mqttErr, removeErr, findErr, pairErr} {
				Expect(connect.CodeOf(err)).To(Equal(connect.CodePermissionDenied))
			}
			Expect(bridges.asked).To(BeEmpty())
		},
		Entry("a user", roles.User),
		Entry("a game master", roles.GM),
	)

	It("saves encrypted, connects and never answers the key", func(ctx SpecContext) {
		start(ctx, integrations.ServerConfig{})
		Expect(check(ctx, integrations.Hue)).To(MatchError(appscenes.ErrNoDriver))
		logCtx, logs := util_test.CaptureLogs(ctx)

		Expect(saveHue(logCtx, bridge, "super-secret")).To(Succeed())

		hue := list(ctx)[integrations.Hue]
		Expect(hue.GetSource()).To(Equal(integrationsv1.IntegrationSource_INTEGRATION_SOURCE_SAVED))
		Expect(hue.GetAddress()).To(Equal(bridge))
		Expect(hue.GetHasSecret()).To(BeTrue())
		Expect(hue.String()).ToNot(ContainSubstring("super-secret"))
		for _, row := range rows(ctx) {
			Expect(row.Value).ToNot(ContainSubstring("super-secret"))
		}
		Expect(logs.String()).To(ContainSubstring("integration saved"))
		Expect(logs.String()).ToNot(ContainSubstring("super-secret"))
		Expect(check(ctx, integrations.Hue)).ToNot(MatchError(appscenes.ErrNoDriver))
	})

	It("connects what was saved again on the next start", func(ctx SpecContext) {
		start(ctx, integrations.ServerConfig{})
		Expect(saveMQTT(ctx, broker, "me", "pass")).To(Succeed())
		Expect(service.AfterShutDown(ctx)).To(Succeed())

		start(ctx, integrations.ServerConfig{})

		Expect(list(ctx)[integrations.MQTT].GetState()).ToNot(Equal(integrationsv1.IntegrationState_INTEGRATION_STATE_NOT_CONFIGURED))
	})

	It("keeps the stored key only for the same bridge", func(ctx SpecContext) {
		start(ctx, integrations.ServerConfig{})
		Expect(saveHue(ctx, bridge, "first")).To(Succeed())

		Expect(saveHue(ctx, bridge, "")).To(Succeed())
		Expect(storedKey(ctx)).To(Equal("first"))

		Expect(connect.CodeOf(saveHue(ctx, "127.0.0.2:1", ""))).To(Equal(connect.CodeInvalidArgument))
		Expect(list(ctx)[integrations.Hue].GetAddress()).To(Equal(bridge))
	})

	It("keeps the stored password only for the same broker and username", func(ctx SpecContext) {
		start(ctx, integrations.ServerConfig{})
		Expect(saveMQTT(ctx, broker, "me", "pass")).To(Succeed())

		Expect(saveMQTT(ctx, broker, "me", "")).To(Succeed())
		Expect(list(ctx)[integrations.MQTT].GetHasSecret()).To(BeTrue())

		Expect(connect.CodeOf(saveMQTT(ctx, "tcp://127.0.0.2:1", "me", ""))).To(Equal(connect.CodeInvalidArgument))
		Expect(connect.CodeOf(saveMQTT(ctx, broker, "other", ""))).To(Equal(connect.CodeInvalidArgument))
	})

	DescribeTable("refuses settings it cannot use",
		func(ctx SpecContext, save func(context.Context) error) {
			start(ctx, integrations.ServerConfig{})

			Expect(connect.CodeOf(save(ctx))).To(Equal(connect.CodeInvalidArgument))
		},
		Entry("a bridge with a scheme", func(ctx context.Context) error { return saveHue(ctx, "https://bridge", "k") }),
		Entry("a new bridge without a key", func(ctx context.Context) error { return saveHue(ctx, bridge, "") }),
		Entry("a broker without a scheme", func(ctx context.Context) error { return saveMQTT(ctx, "broker", "", "") }),
		Entry("a login in the address", func(ctx context.Context) error { return saveMQTT(ctx, "tcp://a:b@broker:1883", "", "") }),
		Entry("a password without a username", func(ctx context.Context) error { return saveMQTT(ctx, broker, "", "p") }),
	)

	It("disconnects and forgets a removed integration", func(ctx SpecContext) {
		start(ctx, integrations.ServerConfig{})
		Expect(saveHue(ctx, bridge, "k")).To(Succeed())

		_, err := handler.Remove(as(roles.Operator)(ctx), connect.NewRequest(&integrationsv1.RemoveIntegrationRequest{Id: "hue"}))

		Expect(err).ToNot(HaveOccurred())
		Expect(list(ctx)[integrations.Hue].GetSource()).To(Equal(integrationsv1.IntegrationSource_INTEGRATION_SOURCE_NONE))
		Expect(check(ctx, integrations.Hue)).To(MatchError(appscenes.ErrNoDriver))
		Expect(rows(ctx)).To(BeEmpty())
	})

	It("leaves what the server configuration sets alone", func(ctx SpecContext) {
		start(ctx, integrations.ServerConfig{
			Hue:  &integrations.HueSettings{Bridge: bridge, AppKey: "from-env"},
			MQTT: &integrations.MQTTSettings{Broker: "tcp://user:pass@127.0.0.1:1"}, //nolint:gosec // a made up login
		})
		operator := as(roles.Operator)(ctx)

		_, removeErr := handler.Remove(operator, connect.NewRequest(&integrationsv1.RemoveIntegrationRequest{Id: "hue"}))
		_, pairErr := handler.PairHue(operator, connect.NewRequest(&integrationsv1.PairHueRequest{Bridge: bridge}))

		for _, err := range []error{saveHue(ctx, bridge, "k"), saveMQTT(ctx, broker, "", ""), removeErr, pairErr} {
			Expect(connect.CodeOf(err)).To(Equal(connect.CodeFailedPrecondition))
		}
		all := list(ctx)
		Expect(all[integrations.Hue].GetSource()).To(Equal(integrationsv1.IntegrationSource_INTEGRATION_SOURCE_SERVER))
		Expect(all[integrations.MQTT].GetAddress()).To(Equal("tcp://127.0.0.1:1"))
		Expect(bridges.asked).To(BeEmpty())
	})

	It("pairs once the button is pressed", func(ctx SpecContext) {
		start(ctx, integrations.ServerConfig{})
		pair := func() (*integrationsv1.PairHueResponse, error) {
			resp, err := handler.PairHue(as(roles.Operator)(ctx), connect.NewRequest(&integrationsv1.PairHueRequest{Bridge: bridge}))
			if err != nil {
				return nil, errors.Join(err)
			}

			return resp.Msg, nil
		}

		waiting, err := pair()
		Expect(err).ToNot(HaveOccurred())
		Expect(waiting.GetButtonNotPressed()).To(BeTrue())
		Expect(rows(ctx)).To(BeEmpty())

		bridges.pressed = true
		paired, err := pair()
		Expect(err).ToNot(HaveOccurred())
		Expect(paired.GetIntegration().GetHasSecret()).To(BeTrue())
		Expect(paired.String()).ToNot(ContainSubstring("paired-key"))
		Expect(storedKey(ctx)).To(Equal("paired-key"))
	})
})
