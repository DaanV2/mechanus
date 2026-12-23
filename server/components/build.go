package components

import (
	"context"
	gohttp "net/http"

	"connectrpc.com/connect"
	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/application/services/authoring"
	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/application/services/characters"
	appdevices "github.com/DaanV2/mechanus/server/application/services/devices"
	"github.com/DaanV2/mechanus/server/application/services/invites"
	"github.com/DaanV2/mechanus/server/application/services/journals"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/application/services/updates"
	"github.com/DaanV2/mechanus/server/application/services/users"
	"github.com/DaanV2/mechanus/server/engine/screens"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/lifecycle"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/screen"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/keyvalue"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/scenestore"
	"github.com/DaanV2/mechanus/server/infrastructure/telemetry"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/cors"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/grpc"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/http"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/http/servers"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/http/web"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/websocket"
)

// BuildServer setup all the necessary components for an api server
func BuildServer(setupCtx context.Context) (*ServerComponents, error) {
	lfManager := lifecycle.NewManager()

	// Configs
	corsCfg := cors.GetCORSConfig()
	serverCfg := servers.GetServerConfig()
	websocketCfg := websocket.GetWebsocketConfig()
	tracingCfg := telemetry.GetConfig()
	authCfg := authentication.GetAuthConfig()

	// Setup OpenTelemetry telemetry
	otelmanager, err := telemetry.Setup(setupCtx, tracingCfg)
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
	storageProvider := keyvalue.DBStorage[*authentication.KeyData](db)

	// Service and Managers
	keyManager, keyErr := authentication.NewKeyManager(storageProvider)
	if keyErr != nil {
		return nil, keyErr
	}
	jwtService := authentication.NewJWTService(jtiService, keyManager).WithOptions(authCfg.JWT)
	keyManager.WithRotation(authCfg.KeyRotation, jwtService.MaxTokenLifetime())
	userService := users.NewService(userRepo)
	campaignService := campaigns.NewService(campaignRepo)
	characterService := characters.NewService(repositories.NewCharacterRepository(db))
	journalService := journals.NewService(repositories.NewJournalRepository(db), userRepo)
	inviteService := invites.NewService(repositories.NewInviteRepository(db), userService, campaignService, authCfg.InviteDuration)
	screenManager := screens.NewScreenManager()
	deviceService := appdevices.NewService(repositories.NewDeviceRepository(db), jwtService, jtiService, screenManager)

	// Scenes: configuration from files, state in the database, devices instructed through drivers
	assetStore, err := assets.NewAppStore()
	if err != nil {
		return nil, err
	}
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
	dispatcher, deviceMonitor, onSceneChange, err := createDispatcher(lfManager, rooms, screenDriver)
	if err != nil {
		return nil, err
	}
	sceneService := appscenes.NewSceneService(sceneConfigs, sceneStates, assetStore,
		appscenes.NewComposer(journalService, campaignService, characterService), dispatcher)
	for _, f := range onSceneChange {
		sceneService.OnSceneChange(f)
	}
	eventBus := appevents.NewEventBus()
	sessionHandler := appscenes.NewSessionHandler(sceneService, eventBus.Sessions)
	screenManager.SetController(screen.NewController(sceneService, rooms))
	// The open pages follow the scene and the journals. Before the devices below: a change waits for those, and the pages
	// shouldn't
	updateService := updates.NewService(updates.DefaultInterval)
	sceneService.OnLiveChange(updateService.SceneChanged)
	journalService.OnChange(updateService.JournalChanged)
	journalService.OnNotesChange(updateService.JournalChanged)
	campaignService.OnMembersChange(updateService.JournalReadersChanged)
	campaignService.OnDelete(updateService.JournalReadersChanged)
	// The devices follow what the scene shows of the campaign
	campaignService.OnDelete(sessionHandler.CampaignDeleted)
	campaignService.OnUpdate(sceneService.Refresh)
	journalService.OnChange(sceneService.Refresh)
	characterService.OnTokenChange(sceneService.CharacterTokenChanged)

	// Servers
	identities := authentication.NewIdentityResolver(jwtService)
	sessions := authentication.NewSessionWatcher(jwtService, websocketCfg.SessionCheckInterval)
	websocketHandler := websocket.NewWebsocketHandler(screenManager, identities, sessions, deviceService.Room(sceneConfigs))

	routerConfig := RouterConfig{
		CORS:    corsCfg,
		Server:  serverCfg,
		Tracing: tracingCfg,
	}
	campaignHandler := grpc.NewCampaignServiceHandler(campaignService, userService)
	characterHandler := grpc.NewCharacterServiceHandler(characterService, campaignHandler, assetStore, assetManager)
	routerSetup := &RouterSetup{
		WebsocketHandler: websocketHandler,
		PagesHandler:     websocket.NewPagesHandler(updateService, identities, sessions, campaignHandler, websocket.DefaultKeepAlive),
		Assets:           assetStore,
		AssetUpload:      http.NewAssetUploadHandler(identities, assetManager, characterHandler),
		WebClient:        installWebClient(setupCtx, serverCfg.StaticFolder),
		HealthChecker:    lfManager,
		ReadyChecker:     lfManager,
		Interceptors: []connect.Interceptor{
			telemetry.TraceGRPCMiddleware(tracingCfg),
			grpc.NewAuthenticator(jwtService),
			&grpc.LoggingInterceptor{}, // After the authenticator, so failed calls are logged with who made them
		},
	}
	routerRpcs := &RouterRPCS{
		Asset:     grpc.NewAssetServiceHandler(assetManager),
		Campaign:  campaignHandler,
		Character: characterHandler,
		Token:     grpc.NewTokenServiceHandler(sceneConfigs, assetStore),
		Journal:   grpc.NewJournalServiceHandler(journalService, campaignHandler, assetStore),
		Login:     grpc.NewLoginServiceHandler(userService, jwtService, jtiService),
		Scene:     grpc.NewSceneServiceHandler(sceneService, sessionHandler, deviceMonitor, sceneConfigs, characterService, userService, campaignService),
		Authoring: grpc.NewAuthoringServiceHandler(authoring.NewService(sceneConfigs), sceneService, screenDriver),
		User:      grpc.NewUserServiceHandler(userService, jtiService, grpc.UserServiceOptions{SignupEnabled: authCfg.SignupEnabled}),
		Invite:    grpc.NewInviteServiceHandler(inviteService),
		Device:    grpc.NewDeviceServiceHandler(identities, deviceService),
	}

	router, err := CreateRouter(routerSetup, routerRpcs, routerConfig)
	if err != nil {
		return nil, err
	}

	server := &ServerComponents{
		Server:     CreateServer(router, serverCfg.Config),
		Users:      userService,
		Devices:    deviceMonitor,
		DB:         db,
		Components: lfManager,
	}
	// sceneService before screenManager: the active scene is saved while screens are still connected
	lfManager.Add(updateService, sceneService, deviceService, screenManager, keyManager, jwtService, db, otelmanager, server.Server, eventBus)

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
