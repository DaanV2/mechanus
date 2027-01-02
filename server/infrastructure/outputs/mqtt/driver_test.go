package mqtt_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"sync"
	"time"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	appdevices "github.com/DaanV2/mechanus/server/application/services/devices"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/mqtt"
	"github.com/charmbracelet/log"
	paho "github.com/eclipse/paho.mqtt.golang"
	mochi "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/hooks/auth"
	"github.com/mochi-mqtt/server/v2/listeners"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const driverClientID = "mechanus-test"

// reconnectWait covers the client's connect timeout, retry and backoff intervals.
const reconnectWait = time.Second * 15

// startBroker runs a real broker in the test process, returns it and the address it listens on.
func startBroker(address string) (*mochi.Server, string, error) {
	server := mochi.New(&mochi.Options{Logger: logging.ToSlog(log.New(io.Discard))})
	if err := server.AddHook(new(auth.AllowHook), nil); err != nil {
		return nil, "", err
	}

	listener := listeners.NewTCP(listeners.Config{ID: "test", Address: address})
	if err := server.AddListener(listener); err != nil {
		return nil, "", err
	}
	if err := server.Serve(); err != nil {
		return nil, "", err
	}

	return server, listener.Address(), nil
}

type received struct {
	topic    string
	payload  string
	retained bool
}

// subscriber is a device on the broker, recording all it receives.
type subscriber struct {
	client paho.Client
	lock   sync.Mutex
	got    []received
}

func subscribe(address, id string, topics ...string) *subscriber {
	GinkgoHelper()

	s := &subscriber{}
	opts := paho.NewClientOptions().AddBroker("tcp://" + address).SetClientID(id).SetOrderMatters(true)
	s.client = paho.NewClient(opts)

	token := s.client.Connect()
	Expect(token.WaitTimeout(time.Second * 5)).To(BeTrue())
	Expect(token.Error()).ToNot(HaveOccurred())

	for _, topic := range topics {
		sub := s.client.Subscribe(topic, 1, func(_ paho.Client, m paho.Message) {
			s.lock.Lock()
			defer s.lock.Unlock()
			s.got = append(s.got, received{m.Topic(), string(m.Payload()), m.Retained()})
		})
		Expect(sub.WaitTimeout(time.Second * 5)).To(BeTrue())
		Expect(sub.Error()).ToNot(HaveOccurred())
	}
	DeferCleanup(func() { s.client.Disconnect(0) })

	return s
}

func (s *subscriber) messages() []received {
	s.lock.Lock()
	defer s.lock.Unlock()

	return append([]received{}, s.got...)
}

// live returns what was received as it was published, leaving out retained copies. The broker sends
// retained messages after acknowledging a subscription, so a publish right after subscribing can
// arrive twice: live, and again as the retained message it just became.
func (s *subscriber) live() []received {
	s.lock.Lock()
	defer s.lock.Unlock()

	var live []received
	for _, m := range s.got {
		if !m.retained {
			live = append(live, m)
		}
	}

	return live
}

var _ = Describe("Driver", func() {
	var (
		broker     *mochi.Server
		stopBroker func()
		address    string
		driver     *mqtt.Driver
		fog        *devices.Device
		ref        scenes.Ref
	)

	newDriver := func() *mqtt.Driver {
		GinkgoHelper()

		d, err := mqtt.NewDriver(&mqtt.Config{Broker: "tcp://" + address, ClientID: driverClientID})
		Expect(err).ToNot(HaveOccurred())
		DeferCleanup(func(ctx SpecContext) { _ = d.AfterShutDown(ctx) })

		return d
	}

	connect := func(ctx context.Context, d *mqtt.Driver) {
		GinkgoHelper()

		Expect(d.AfterInitialize(ctx)).To(Succeed())
		Eventually(func() error { return d.CheckDevice(ctx, fog) }, "5s").Should(Succeed())
	}

	BeforeEach(func() {
		var err error
		broker, address, err = startBroker("127.0.0.1:0")
		Expect(err).ToNot(HaveOccurred())
		closeBroker := sync.OnceValue(broker.Close)
		stopBroker = func() { Expect(closeBroker()).To(Succeed()) }
		DeferCleanup(closeBroker)

		driver = newDriver()
		fog = &devices.Device{ID: "fog", Kind: devices.KindCustom, Integration: devices.IntegrationMQTT}
		ref = scenes.Ref{SceneID: "tavern", VariantID: "night"}
	})

	Describe("Topic", func() {
		It("defaults to the device's set topic", func() {
			Expect(mqtt.Topic(fog)).To(Equal("mechanus/devices/fog/set"))
		})

		It("comes from the device config when set", func() {
			fog.Config = map[string]string{mqtt.DeviceConfigTopic: "props/fog"}
			Expect(mqtt.Topic(fog)).To(Equal("props/fog"))
		})

		DescribeTable("rejects what cannot be published to",
			func(topic string) {
				fog.Config = map[string]string{mqtt.DeviceConfigTopic: topic}
				_, err := mqtt.Topic(fog)
				Expect(err).To(MatchError(mqtt.ErrInvalidTopic))
			},
			Entry("single level wildcard", "props/+/fog"),
			Entry("multi level wildcard", "props/#"),
		)
	})

	Describe("Apply", func() {
		BeforeEach(func(ctx SpecContext) { connect(ctx, driver) })

		It("publishes the payload in an envelope", func(ctx SpecContext) {
			device := subscribe(address, "device", "mechanus/devices/fog/set")

			instruction := scenes.CustomInstruction{Payload: json.RawMessage(`{"burst":3,"keep":"as is"}`)}
			Expect(driver.Apply(ctx, ref, "smoke", fog, instruction)).To(Succeed())

			Eventually(device.live).Should(HaveLen(1))
			Expect(device.live()[0].payload).To(MatchJSON(`{
				"scene": "tavern",
				"variant": "night",
				"target": "smoke",
				"payload": {"burst": 3, "keep": "as is"}
			}`))
		})

		It("publishes retained, so a device that connects later gets it", func(ctx SpecContext) {
			Expect(driver.Apply(ctx, ref, "smoke", fog, scenes.CustomInstruction{Payload: json.RawMessage(`1`)})).To(Succeed())
			Expect(driver.Apply(ctx, ref, "smoke", fog, scenes.CustomInstruction{Payload: json.RawMessage(`2`)})).To(Succeed())

			late := subscribe(address, "late", "mechanus/devices/fog/set")

			Eventually(late.messages).Should(HaveLen(1), "only the latest is retained")
			Expect(late.messages()[0].retained).To(BeTrue())
			Expect(late.messages()[0].payload).To(ContainSubstring(`"payload":2`))
		})

		It("publishes to the topic from the device config", func(ctx SpecContext) {
			fog.Config = map[string]string{mqtt.DeviceConfigTopic: "props/fog"}
			device := subscribe(address, "device", "props/fog")

			Expect(driver.Apply(ctx, ref, "smoke", fog, scenes.CustomInstruction{Payload: json.RawMessage(`1`)})).To(Succeed())

			Eventually(device.live).Should(HaveLen(1))
		})

		It("ignores other kinds of instructions", func(ctx SpecContext) {
			device := subscribe(address, "device", "#")
			Eventually(device.messages).Should(HaveLen(1), "the retained status")

			Expect(driver.Apply(ctx, ref, "smoke", fog, scenes.LightInstruction{On: true})).To(Succeed())

			Consistently(device.messages, "100ms").Should(HaveLen(1))
		})
	})

	Describe("with one failing device in a scene", func() {
		It("still instructs the other devices", func(ctx SpecContext) {
			connect(ctx, driver)

			room := devices.NewRoom("room", "Room")
			room.AddDevice(&devices.Device{ID: "a-broken", Kind: devices.KindCustom, Integration: devices.IntegrationMQTT, Config: map[string]string{mqtt.DeviceConfigTopic: "props/#"}})
			room.AddDevice(fog)
			Expect(room.Bind("smoke", "a-broken")).To(Succeed())
			Expect(room.Bind("smoke", "fog")).To(Succeed())

			monitor := appdevices.NewMonitor(staticRoom{room}, time.Second)
			service := appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
				Configs:    staticScene{&scenes.Config{ID: "tavern", Instructions: scenes.Instructions{Custom: map[string]scenes.CustomInstruction{"smoke": {Payload: json.RawMessage(`{"burst":1}`)}}}}},
				States:     noState{},
				Sessions:   appscenes.NewSessionHandler(noState{}, &appevents.SessionEvents{}),
				Events:     &appevents.SceneEvents{},
				Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
				Dispatcher: appscenes.NewDispatcher(staticRoom{room}, nil, monitor.Track(driver)),
			})
			_, err := service.SwitchCampaign(ctx, "campaign")
			Expect(err).ToNot(HaveOccurred())

			device := subscribe(address, "device", "mechanus/devices/fog/set")
			change, err := service.Activate(ctx, "tavern", "")

			Expect(err).ToNot(HaveOccurred(), "the scene is active regardless")
			Expect(change.DeviceErrors).To(ConsistOf(And(MatchError(mqtt.ErrInvalidTopic), MatchError(ContainSubstring(`device "a-broken"`)))))
			Eventually(device.live).Should(HaveLen(1))

			statuses, err := monitor.Statuses(ctx)
			Expect(err).ToNot(HaveOccurred())
			Expect(statuses).To(HaveLen(2))
			Expect(statuses[0].State).To(Equal(devices.StateOffline))
			Expect(statuses[1].State).To(Equal(devices.StateOnline))
		})
	})

	Describe("SceneChanged", func() {
		BeforeEach(func(ctx SpecContext) { connect(ctx, driver) })

		It("publishes the change to the scene event topic, not retained", func(ctx SpecContext) {
			listener := subscribe(address, "listener", mqtt.TopicSceneEvents)

			driver.SceneChanged(ctx, &scenes.Transition{From: scenes.Ref{SceneID: "road"}, To: ref})

			Eventually(listener.messages).Should(HaveLen(1))
			Expect(listener.messages()[0].payload).To(MatchJSON(`{
				"scene": "tavern",
				"variant": "night",
				"from": {"scene": "road", "variant": ""}
			}`))

			late := subscribe(address, "late", mqtt.TopicSceneEvents)
			Consistently(late.messages, "100ms").Should(BeEmpty())
		})

		It("leaves out where it came from when no scene was active", func(ctx SpecContext) {
			listener := subscribe(address, "listener", mqtt.TopicSceneEvents)

			driver.SceneChanged(ctx, &scenes.Transition{To: ref})

			Eventually(listener.messages).Should(HaveLen(1))
			Expect(listener.messages()[0].payload).To(MatchJSON(`{"scene": "tavern", "variant": "night"}`))
		})
	})

	Describe("availability", func() {
		It("announces online, retained", func(ctx SpecContext) {
			connect(ctx, driver)

			late := subscribe(address, "late", mqtt.TopicStatus)
			Eventually(late.messages).Should(ContainElement(received{mqtt.TopicStatus, mqtt.StatusOnline, true}))
		})

		It("has the broker publish its last will when the connection drops", func(ctx SpecContext) {
			connect(ctx, driver)
			status := subscribe(address, "status", mqtt.TopicStatus)
			Eventually(status.messages).Should(ConsistOf(received{mqtt.TopicStatus, mqtt.StatusOnline, true}))

			client, ok := broker.Clients.Get(driverClientID)
			Expect(ok).To(BeTrue())
			client.Stop(errors.New("connection dropped by test"))

			Eventually(status.messages, "5s").Should(ContainElement(received{mqtt.TopicStatus, mqtt.StatusOffline, false}))
		})

		It("announces offline itself on a clean shutdown", func(ctx SpecContext) {
			connect(ctx, driver)
			status := subscribe(address, "status", mqtt.TopicStatus)
			Eventually(status.messages).Should(HaveLen(1))

			Expect(driver.AfterShutDown(ctx)).To(Succeed())

			Eventually(status.messages).Should(HaveLen(2))
			Expect(status.messages()[1].payload).To(Equal(mqtt.StatusOffline))

			late := subscribe(address, "late", mqtt.TopicStatus)
			Eventually(late.messages).Should(ConsistOf(received{mqtt.TopicStatus, mqtt.StatusOffline, true}))
		})
	})

	Describe("when the broker is down", func() {
		It("does not hold up starting the server", func(ctx SpecContext) {
			stopBroker()
			Expect(driver.AfterInitialize(ctx)).To(Succeed())
			Eventually(func() error { return driver.CheckDevice(ctx, fog) }, "5s").Should(MatchError(ContainSubstring("connect")))
		})

		It("fails right away", func(ctx SpecContext) {
			start := time.Now()
			err := driver.Apply(ctx, ref, "smoke", fog, scenes.CustomInstruction{Payload: json.RawMessage(`1`)})

			Expect(err).To(MatchError(mqtt.ErrNotConnected))
			Expect(time.Since(start)).To(BeNumerically("<", time.Second))
			Expect(driver.CheckDevice(ctx, fog)).To(MatchError(mqtt.ErrNotConnected))
		})

		It("does not wait long on a broker that accepts a connection but never answers", func(ctx SpecContext) {
			stopBroker()

			var silent net.Listener
			Eventually(func() (err error) {
				silent, err = (&net.ListenConfig{}).Listen(ctx, "tcp", address)

				return err
			}, "5s", "100ms").Should(Succeed())

			accepted := make(chan net.Conn, 1)
			go func() {
				if conn, err := silent.Accept(); err == nil {
					accepted <- conn
				}
			}()

			Expect(driver.AfterInitialize(ctx)).To(Succeed())

			var conn net.Conn
			Eventually(accepted, "5s").Should(Receive(&conn))
			DeferCleanup(func() { _ = conn.Close() })
			Expect(silent.Close()).To(Succeed())

			restarted, _, err := startBroker(address)
			Expect(err).ToNot(HaveOccurred())
			DeferCleanup(func() { _ = restarted.Close() })

			Eventually(func() error { return driver.CheckDevice(ctx, fog) }, reconnectWait).Should(Succeed())
		})

		It("delivers the latest instruction per topic once it is back", func(ctx SpecContext) {
			connect(ctx, driver)
			stopBroker()
			Eventually(func() error { return driver.CheckDevice(ctx, fog) }, "5s").Should(MatchError(mqtt.ErrNotConnected))

			instruct := func(payload string) {
				GinkgoHelper()
				err := driver.Apply(ctx, ref, "smoke", fog, scenes.CustomInstruction{Payload: json.RawMessage(payload)})
				Expect(err).To(MatchError(mqtt.ErrNotConnected))
			}
			instruct(`"old"`)
			instruct(`"new"`)

			var restarted *mochi.Server
			Eventually(func() (err error) {
				restarted, _, err = startBroker(address)

				return err
			}, "5s", "100ms").Should(Succeed())
			DeferCleanup(func() { _ = restarted.Close() })

			Eventually(func() error { return driver.CheckDevice(ctx, fog) }, reconnectWait).Should(Succeed())

			device := subscribe(address, "device", "mechanus/devices/fog/set")
			Eventually(device.messages).Should(HaveLen(1))
			Expect(device.messages()[0].retained).To(BeTrue())
			Expect(device.messages()[0].payload).To(ContainSubstring(`"payload":"new"`))
		})
	})

	Describe("Config", func() {
		DescribeTable("Validate",
			func(broker string, valid bool) {
				cfg := mqtt.Config{Broker: broker}
				if valid {
					Expect(cfg.Validate()).To(Succeed())
				} else {
					Expect(cfg.Validate()).To(MatchError(mqtt.ErrInvalidBroker))
				}
			},
			Entry("tcp", "tcp://192.168.1.10:1883", true),
			Entry("tls", "tls://broker.local:8883", true),
			Entry("websocket", "ws://broker.local:9001", true),
			Entry("no scheme", "192.168.1.10:1883", false),
			Entry("no host", "tcp://", false),
			Entry("unknown scheme", "http://broker.local", false),
		)

		It("leaves a password in the address out of the error", func() {
			const secret = "hunter2"
			cfg := mqtt.Config{Broker: "http://user:" + secret + "@broker.local"}
			Expect(cfg.Validate().Error()).ToNot(ContainSubstring(secret))
		})

		It("is disabled without a broker", func() {
			cfg := mqtt.Config{}
			Expect(cfg.Enabled()).To(BeFalse())
		})
	})
})

type staticRoom struct{ room *devices.Room }

func (r staticRoom) CurrentRoom(context.Context) (*devices.Room, error) { return r.room, nil }

// staticScene is a store holding a single scene.
type staticScene struct{ cfg *scenes.Config }

func (s staticScene) GetSceneConfig(context.Context, string) (*scenes.Config, error) {
	return s.cfg, nil
}

func (s staticScene) ListSceneConfigs(ctx context.Context) ([]*scenes.Config, error) {
	cfg, err := s.GetSceneConfig(ctx, s.cfg.ID)

	return []*scenes.Config{cfg}, err
}

// noState is a store for scenes that are never saved.
type noState struct{}

func (noState) LoadSceneState(context.Context, string, string) (*scenes.State, error) {
	return nil, scenes.ErrStateNotFound
}

func (noState) SaveSceneState(context.Context, string, *scenes.State) error { return nil }

func (noState) CurrentCampaign(context.Context) (string, error) { return "", nil }

func (noState) SetCurrentCampaign(context.Context, string) error { return nil }

func (noState) LoadSession(_ context.Context, id string) (scenes.Session, error) {
	return scenes.Session{CampaignID: id}, nil
}

func (noState) SaveSession(context.Context, scenes.Session) error { return nil }

func (staticScene) ResolveSharedTokens(context.Context, *scenes.Config) {}

func (noState) DeleteScene(context.Context, string) error { return nil }
