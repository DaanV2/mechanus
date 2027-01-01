package components

import (
	"context"
	gohttp "net/http"

	"connectrpc.com/connect"
	"connectrpc.com/grpchealth"
	"connectrpc.com/grpcreflect"
	appdevices "github.com/DaanV2/mechanus/server/application/services/devices"
	"github.com/DaanV2/mechanus/server/application/services/users"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/health"
	"github.com/DaanV2/mechanus/server/infrastructure/lifecycle"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/telemetry"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/cors"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/http"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/http/routers"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/http/servers"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/mdns"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/websocket"
	"github.com/DaanV2/mechanus/server/mechanus"
	"github.com/DaanV2/mechanus/server/proto/assets/v1/assetsv1connect"
	"github.com/DaanV2/mechanus/server/proto/campaigns/v1/campaignsv1connect"
	"github.com/DaanV2/mechanus/server/proto/devices/v1/devicesv1connect"
	"github.com/DaanV2/mechanus/server/proto/events/v1/eventsv1connect"
	"github.com/DaanV2/mechanus/server/proto/integrations/v1/integrationsv1connect"
	"github.com/DaanV2/mechanus/server/proto/scenes/v1/scenesv1connect"
	"github.com/DaanV2/mechanus/server/proto/tokens/v1/tokensv1connect"
	"github.com/DaanV2/mechanus/server/proto/users/v1/usersv1connect"
)

// ServerComponents holds the main server and its core components.
type ServerComponents struct {
	Server     *servers.Server
	Users      *users.Service
	Devices    *appdevices.Monitor
	DB         *persistence.DB
	Components *lifecycle.Manager
}

// CreateMDNSServer creates a new mDNS server with the provided configuration.
func CreateMDNSServer(ctx context.Context, conf mdns.ServerConfig) (*mdns.Server, error) {
	return mdns.NewServer(ctx, conf)
}

// RouterSetup contains the setup dependencies for creating a router.
type RouterSetup struct {
	HealthChecker    health.HealthCheck
	Interceptors     []connect.Interceptor
	ReadyChecker     health.ReadyCheck
	WebsocketHandler *websocket.WebsocketHandler
	PagesHandler     *websocket.PagesHandler
	EventsHandler    *websocket.EventsHandler
	Assets           gohttp.Handler    // Serves scene and shared assets under assets.RoutePrefix
	AssetUpload      gohttp.Handler    // Receives asset uploads on http.AssetUploadRoute
	WebClient        gohttp.FileSystem // The web client served under /, falls back to the static folder when nil
}

// RouterRPCS contains the gRPC service handlers for the router.
type RouterRPCS struct {
	Asset     assetsv1connect.AssetServiceHandler
	Token     tokensv1connect.TokenServiceHandler
	Campaign  campaignsv1connect.CampaignServiceHandler
	Character campaignsv1connect.CharacterServiceHandler
	Journal   campaignsv1connect.JournalServiceHandler
	Login     usersv1connect.LoginServiceHandler
	Scene     scenesv1connect.SceneServiceHandler
	Authoring scenesv1connect.AuthoringServiceHandler
	Primitive scenesv1connect.PrimitiveServiceHandler
	User      usersv1connect.UserServiceHandler
	Invite    usersv1connect.InviteServiceHandler
	Device    devicesv1connect.DeviceServiceHandler
	EventAPI  eventsv1connect.EventApiServiceHandler

	Integration integrationsv1connect.IntegrationServiceHandler
}

// RouterConfig contains the configuration for creating a router.
type RouterConfig struct {
	CORS    *cors.CORSConfig
	Server  *servers.ServerConfig
	Tracing *telemetry.Config
}

// CreateRouter creates an HTTP handler with all routes, middleware, and services configured.
func CreateRouter(setup *RouterSetup, rpcs *RouterRPCS, cfgs RouterConfig) (gohttp.Handler, error) {
	healthServ := health.NewHealthService(setup.HealthChecker)
	readyServ := health.NewReadyService(setup.ReadyChecker)

	grpcOpts := []connect.HandlerOption{
		connect.WithInterceptors(setup.Interceptors...),
	}

	reflecter := grpcreflect.NewStaticReflector(
		assetsv1connect.AssetServiceName,
		tokensv1connect.TokenServiceName,
		campaignsv1connect.CampaignServiceName,
		campaignsv1connect.CharacterServiceName,
		campaignsv1connect.JournalServiceName,
		usersv1connect.LoginServiceName,
		scenesv1connect.SceneServiceName,
		scenesv1connect.AuthoringServiceName,
		scenesv1connect.PrimitiveServiceName,
		usersv1connect.UserServiceName,
		usersv1connect.InviteServiceName,
		devicesv1connect.DeviceServiceName,
		eventsv1connect.EventApiServiceName,
		integrationsv1connect.IntegrationServiceName,
		grpchealth.HealthV1ServiceName,
	)

	webClient := setup.WebClient
	if webClient == nil {
		webClient = gohttp.Dir(cfgs.Server.StaticFolder)
	}

	wrouter := websocket.NewWebsocketRouter(setup.WebsocketHandler, setup.PagesHandler, setup.EventsHandler)
	router := routers.CreateRouter(
		// gRPC
		routers.WithGrpcRoute(assetsv1connect.NewAssetServiceHandler, rpcs.Asset, grpcOpts),
		routers.WithGrpcRoute(tokensv1connect.NewTokenServiceHandler, rpcs.Token, grpcOpts),
		routers.WithGrpcRoute(campaignsv1connect.NewCampaignServiceHandler, rpcs.Campaign, grpcOpts),
		routers.WithGrpcRoute(campaignsv1connect.NewCharacterServiceHandler, rpcs.Character, grpcOpts),
		routers.WithGrpcRoute(campaignsv1connect.NewJournalServiceHandler, rpcs.Journal, grpcOpts),
		routers.WithGrpcRoute(usersv1connect.NewLoginServiceHandler, rpcs.Login, grpcOpts),
		routers.WithGrpcRoute(scenesv1connect.NewSceneServiceHandler, rpcs.Scene, grpcOpts),
		routers.WithGrpcRoute(scenesv1connect.NewAuthoringServiceHandler, rpcs.Authoring, grpcOpts),
		routers.WithGrpcRoute(scenesv1connect.NewPrimitiveServiceHandler, rpcs.Primitive, grpcOpts),
		routers.WithGrpcRoute(usersv1connect.NewUserServiceHandler, rpcs.User, grpcOpts),
		routers.WithGrpcRoute(usersv1connect.NewInviteServiceHandler, rpcs.Invite, grpcOpts),
		routers.WithGrpcRoute(devicesv1connect.NewDeviceServiceHandler, rpcs.Device, grpcOpts),
		routers.WithGrpcRoute(eventsv1connect.NewEventApiServiceHandler, rpcs.EventAPI, grpcOpts),
		routers.WithGrpcRoute(integrationsv1connect.NewIntegrationServiceHandler, rpcs.Integration, grpcOpts),
		// gRPC utils
		routers.WithGrpcRoute(grpcreflect.NewHandlerV1, reflecter, grpcOpts),
		routers.WithGrpcRoute(grpcreflect.NewHandlerV1Alpha, reflecter, grpcOpts),
		routers.WithGrpcRoute(grpchealth.NewHandler, grpchealth.Checker(healthServ), grpcOpts),

		// http
		routers.WithHandle("/", gohttp.FileServer(webClient)),
		routers.WithHandle(assets.RoutePrefix, setup.Assets),
		routers.WithHandle(http.AssetUploadRoute, setup.AssetUpload),
		// http utils
		routers.WithHandle("/health", healthServ),
		routers.WithHandle("/healthz", healthServ),
		routers.WithHandle("/ready", readyServ),
		routers.WithHandle("/readyz", readyServ),
	)

	hrouter := gohttp.Handler(router)
	hrouter = cors.NewCORSHandler(cfgs.CORS, hrouter)
	hrouter = http.NewWebsocketSplitter(wrouter, hrouter)
	hrouter = telemetry.TraceHttpMiddleware(cfgs.Tracing, hrouter)
	hrouter = logging.HttpMiddleware(hrouter)
	if cfgs.Server.TrustProxyHeaders {
		hrouter = http.NewForwardedHeaders(hrouter)
	}

	return hrouter, nil
}

// CreateServer creates a new HTTP server with the provided handler and configuration.
func CreateServer(router gohttp.Handler, conf servers.Config) *servers.Server {
	p := new(gohttp.Protocols)
	p.SetHTTP1(true)
	p.SetHTTP2(true)
	p.SetUnencryptedHTTP2(true)

	return servers.NewServer(
		mechanus.SERVICE_NAME,
		router,
		conf,
		servers.WithProtocols(p),
	)
}
