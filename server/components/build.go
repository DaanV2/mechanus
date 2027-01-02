package components

import (
	"context"
	"fmt"
	gohttp "net/http"
	"path/filepath"

	"connectrpc.com/connect"
	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/application/services/audit"
	"github.com/DaanV2/mechanus/server/application/services/authoring"
	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/application/services/characters"
	appdevices "github.com/DaanV2/mechanus/server/application/services/devices"
	"github.com/DaanV2/mechanus/server/application/services/eventapi"
	"github.com/DaanV2/mechanus/server/application/services/invites"
	"github.com/DaanV2/mechanus/server/application/services/journals"
	"github.com/DaanV2/mechanus/server/application/services/primitives"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/application/services/tokens"
	"github.com/DaanV2/mechanus/server/application/services/updates"
	"github.com/DaanV2/mechanus/server/application/services/users"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/config/paths"
	"github.com/DaanV2/mechanus/server/infrastructure/lifecycle"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/connections"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/mqtt"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/screen"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/auditlog"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/keyvalue"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/scenestore"
	"github.com/DaanV2/mechanus/server/infrastructure/secrets"
	"github.com/DaanV2/mechanus/server/infrastructure/telemetry"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/cors"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/grpc"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/http"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/http/servers"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/http/web"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/mdns"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/websocket"
)

// RouterConfig contains the configuration for creating a router.
type RouterConfig struct {
	CORS    *cors.CORSConfig
	Server  *servers.ServerConfig
	Tracing *telemetry.Config
}

func GetRouterConfig() *RouterConfig {
	return &RouterConfig{
		CORS:    cors.GetCORSConfig(),
		Server:  servers.GetServerConfig(),
		Tracing: telemetry.GetConfig(),
	}
}

// BuildServer setup all the necessary components for an api server
func BuildServer(setupCtx context.Context) (*ServerComponents, error) {
	lfManager := lifecycle.NewManager()

	// Configs
	websocketCfg := websocket.GetWebsocketConfig()
	authCfg := authentication.GetAuthConfig()
	routerConfig := GetRouterConfig()

	// Setup OpenTelemetry telemetry
	otelmanager, err := telemetry.Setup(setupCtx, routerConfig.Tracing)
	if err != nil {
		return nil, err
	}
	// Only now the tracer provider exists, gives the setup work (migrations, ...) a parent span
	setupCtx, span, _ := telemetry.SpanLogger(setupCtx, "server.build")
	defer span.End()

	// Storage
	v, dbErr := GetDatabaseOptions()
	if dbErr != nil {
		return nil, dbErr
	}

	db, dbErr := SetupDatabase(setupCtx, v...)
	if dbErr != nil {
		return nil, dbErr
	}

	userRepo := repositories.NewUserRepository(db)
	campaignRepo := repositories.NewCampaignRepository(db)
	jtiService := authentication.NewJTIService(db)
	assetStore, err := assets.NewAppStore()
	if err != nil {
		return nil, err
	}

	// Before anything reads a secret
	box, err := OpenSecrets(setupCtx, db, secrets.GetConfig())
	if err != nil {
		return nil, fmt.Errorf("preparing the stored secrets: %w", err)
	}

	storageProvider := keyvalue.SecretDBStorage[*authentication.KeyData](db, box)

	// Service and Managers
	keyManager, keyErr := authentication.NewKeyManager(storageProvider)
	if keyErr != nil {
		return nil, keyErr
	}
	jwtService := authentication.NewJWTService(jtiService, keyManager).WithOptions(authCfg.JWT)
	// API tokens live much longer than sessions, the keys that signed them have to be kept for as long
	keyManager.WithRotation(authCfg.KeyRotation, max(jwtService.MaxTokenLifetime(), eventapi.MaxTokenLifetime+authentication.JWT_LEEWAY))

	// Managers
	screenManager := screens.NewScreenManager()
	eventBus := appevents.NewEventBus()

	// Services
	userService := users.NewService(userRepo, jtiService)
	campaignService := campaigns.NewService(campaignRepo, eventBus.Campaigns)
	characterService := characters.NewService(repositories.NewCharacterRepository(db), eventBus.Characters, assetStore)
	journalService := journals.NewService(repositories.NewJournalRepository(db), userRepo, eventBus.Journals)
	inviteService := invites.NewService(repositories.NewInviteRepository(db), userService, campaignService, authCfg.InviteDuration)
	deviceService := appdevices.NewService(repositories.NewDeviceRepository(db), jwtService, jtiService, screenManager)

	// Scenes: configuration from files, state in the database, devices instructed through drivers
	sceneConfigs, err := scenestore.NewFileConfigStore(setupCtx, scenestore.RoomID)
	if err != nil {
		return nil, err
	}
	sceneStates, err := scenestore.NewDBStateStore(db)
	if err != nil {
		return nil, err
	}
	assetManager, err := assets.NewAppManager(assetStore, sceneConfigs, assets.MaxUploadSize())
	if err != nil {
		return nil, err
	}
	screenDriver := screen.NewDriver(screenManager, assetStore)
	rooms := deviceService.Room(sceneConfigs)
	links := connections.NewManager(mqtt.GetConfig().ClientID)
	integrationService, err := createIntegrations(db, box, links)
	if err != nil {
		return nil, err
	}
	dispatcher, deviceMonitor, err := createDispatcher(eventBus.Scenes, rooms, screenDriver, links)
	if err != nil {
		return nil, err
	}
	sessionHandler := appscenes.NewSessionHandler(sceneStates, eventBus.Sessions)
	sceneService := appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
		Configs:    sceneConfigs,
		States:     sceneStates,
		Sessions:   sessionHandler,
		Events:     eventBus.Scenes,
		Maps:       assetStore,
		Composer:   appscenes.NewComposer(journalService, campaignService, characterService, campaignService, characterService),
		Dispatcher: dispatcher,
	})
	screenMessages := screens.NewMessageHandler(screens.NewController(sceneService))
	updateService := updates.NewService(updates.DefaultInterval)
	autosaver := appscenes.NewAutosaver(sceneService, appscenes.DefaultSaveDelay)
	eventHub := eventapi.NewHub()
	apiTokens := eventapi.NewTokens(repositories.NewAPITokenRepository(db), jwtService, jtiService, eventHub)
	externalMessages := eventapi.NewMessages(eventBus.Messages, sessionHandler)
	// With the database: kept in containers, and never served like the assets of the config folder
	stateDir, err := paths.GetStateDir()
	if err != nil {
		return nil, fmt.Errorf("finding the state folder: %w", err)
	}
	auditLog := audit.NewLog(auditlog.NewWriter(filepath.Join(stateDir, "campaigns"), auditlog.MaxFileSize))
	ConnectEvents(eventBus, updateService, sceneService, autosaver, eventHub, auditLog)

	// Servers
	identities := authentication.NewIdentityResolver(jwtService)
	sessions := authentication.NewSessionWatcher(jwtService, websocketCfg.SessionCheckInterval)
	websocketHandler := websocket.NewWebsocketHandler(screenManager, screenMessages, identities, sessions, deviceService.Room(sceneConfigs))

	mdnsCfg := mdns.GetServerConfig(routerConfig.Server.Port)
	// Without mDNS the server is still reachable by its address, so failing to listen only warns
	mdnsServer, mdnsErr := CreateMDNSServer(mdnsCfg)
	if mdnsErr != nil {
		mdns.ServerLogger.From(setupCtx).Warn("couldn't listen for mDNS, the server isn't announced on the LAN", "error", mdnsErr)
	}

	campaignHandler := grpc.NewCampaignServiceHandler(campaignService, userService)
	characterAccess := characters.NewAccess(characterService, campaignService)
	characterHandler := grpc.NewCharacterServiceHandler(characterService, characterAccess, campaignHandler, assetManager)

	// Router Setup
	routerSetup := &RouterSetup{
		WebsocketHandler: websocketHandler,
		PagesHandler:     websocket.NewPagesHandler(updateService, identities, sessions, campaignHandler, websocket.DefaultKeepAlive),
		EventsHandler:    websocket.NewEventsHandler(apiTokens, eventHub, sessions, sceneService, externalMessages, websocket.DefaultKeepAlive),
		Assets:           assetStore,
		AssetUpload:      http.NewAssetUploadHandler(identities, assetManager, characterAccess),
		WebClient:        installWebClient(setupCtx, routerConfig.Server.StaticFolder),
		HealthChecker:    lfManager,
		ReadyChecker:     lfManager,
		Interceptors: []connect.Interceptor{
			telemetry.TraceGRPCMiddleware(routerConfig.Tracing),
			grpc.NewAuthenticator(jwtService),
			&grpc.LoggingInterceptor{}, // After the authenticator, so failed calls are logged with who made them
		},
	}
	routerRpcs := &RouterRPCS{
		Asset:     grpc.NewAssetServiceHandler(assetManager),
		Campaign:  campaignHandler,
		Character: characterHandler,
		Token:     grpc.NewTokenServiceHandler(tokens.NewService(sceneConfigs, assetStore)),
		Journal:   grpc.NewJournalServiceHandler(journalService, journals.NewAccess(journalService, campaignService), campaignHandler, assetStore),
		Login:     grpc.NewLoginServiceHandler(users.NewAuthenticator(userService), userService, jwtService, jtiService),
		Scene:     grpc.NewSceneServiceHandler(sceneService, deviceMonitor, sceneConfigs, characterService, userService, campaignService),
		Primitive: grpc.NewPrimitiveServiceHandler(primitives.NewService(sceneService, characterService, campaignService)),
		Authoring: grpc.NewAuthoringServiceHandler(authoring.NewService(sceneConfigs, sceneService), sceneService, screenDriver),
		User:      grpc.NewUserServiceHandler(userService, grpc.UserServiceOptions{SignupEnabled: authCfg.SignupEnabled}),
		Invite:    grpc.NewInviteServiceHandler(inviteService),
		Device:    grpc.NewDeviceServiceHandler(identities, deviceService, mdns.NewAddresses(mdnsCfg)),
		EventAPI:  grpc.NewEventAPIServiceHandler(apiTokens, externalMessages),

		Integration: grpc.NewIntegrationServiceHandler(integrationService),
	}

	router, err := CreateRouter(routerSetup, routerRpcs, routerConfig)
	if err != nil {
		return nil, err
	}

	// Server

	server := &ServerComponents{
		Server:     CreateServer(router, routerConfig.Server.Config),
		Users:      userService,
		Devices:    deviceMonitor,
		DB:         db,
		Components: lfManager,
	}
	// sceneService before screenManager: the active scene is saved while screens are still connected
	lfManager.Add(integrationService, updateService, eventHub, autosaver, sceneService, deviceService, screenManager, keyManager, jwtService, db, otelmanager, server.Server, mdnsServer, eventBus)

	return server, nil
}

// installWebClient makes sure the static folder holds the web client built into the binary, see
// [web.Install].
func installWebClient(ctx context.Context, folder string) gohttp.FileSystem {
	client, ok := web.Embedded()
	if !ok {
		return web.Install(ctx, folder, nil)
	}

	return web.Install(ctx, folder, client)
}
