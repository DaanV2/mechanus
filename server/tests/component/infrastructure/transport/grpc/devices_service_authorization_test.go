package grpc_test

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"time"

	"connectrpc.com/connect"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	appdevices "github.com/DaanV2/mechanus/server/application/services/devices"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/grpc"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens"
	devicesv1 "github.com/DaanV2/mechanus/server/proto/devices/v1"
	"github.com/DaanV2/mechanus/server/proto/devices/v1/devicesv1connect"
)

// deviceProcedure is one procedure of the device service, as called by the authorization specs.
type deviceProcedure struct {
	adminOnly bool
	// call sends a request that succeeds when the caller is allowed
	call func(ctx context.Context, headers http.Header) error
	// callInvalid sends a request that gets refused for its content, when the caller is allowed
	callInvalid func(ctx context.Context, headers http.Header) error
	// invalidRefusal is the code an allowed caller gets for callInvalid, zero when the request has no content to refuse
	invalidRefusal connect.Code
}

// credential is a named way of (not) saying who is calling.
type credential struct {
	name    string
	headers func(ctx context.Context) http.Header
}

// beRefused matches a connect error with the code and message.
func beRefused(code connect.Code, message string) OmegaMatcher {
	return And(
		HaveConnectCode(code),
		WithTransform(func(err error) string {
			var cerr *connect.Error
			if !errors.As(err, &cerr) {
				return ""
			}

			return cerr.Message()
		}, Equal(message)),
	)
}

func authorizationHeader(values ...string) http.Header {
	headers := http.Header{}
	for _, value := range values {
		headers.Add("Authorization", value)
	}

	return headers
}

func accessCookie(token string) string {
	return authentication.AccessTokenCookie + "=" + url.PathEscape("Bearer "+token)
}

func withHeaders[T any](message *T, headers http.Header) *connect.Request[T] {
	req := connect.NewRequest(message)
	for key, values := range headers {
		for _, value := range values {
			req.Header().Add(key, value)
		}
	}

	return req
}

var _ = Describe("DeviceService authorization", func() {
	const (
		refusedMessage   = "invalid credential"
		identityRequired = "authentication required"
		notAllowed       = "not allowed"
	)

	var (
		env     *authEnv
		service *appdevices.Service
		repo    *repositories.DeviceRepository
		client  devicesv1connect.DeviceServiceClient

		adminID      string
		adminTokens  *authentication.TokenPair
		device       *devicesv1.DeviceTokens // Of the paired device "tv-1"
		pendingCode  string                  // Shown by "tv-pending", which is waiting to be confirmed
		pendingEnded chan error              // Receives why the stream of "tv-pending" ended
	)

	session := func(ctx context.Context, userRoles ...string) *authentication.TokenPair {
		GinkgoHelper()

		tokens, err := env.jwts.CreateSession(ctx, env.createUser(ctx, "password", userRoles...), authentication.GrantPassword)
		Expect(err).ShouldNot(HaveOccurred())

		return tokens
	}

	// openPairing keeps a pairing stream of the device open until the spec ends, and returns the code it has to show
	openPairing := func(ctx context.Context, deviceID string) (string, <-chan *devicesv1.PairResponse, chan error) {
		GinkgoHelper()

		streamCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
		DeferCleanup(cancel)

		stream, err := client.Pair(streamCtx, withHeaders(&devicesv1.PairRequest{}, http.Header{authentication.DeviceIDHeader: {deviceID}}))
		Expect(err).ShouldNot(HaveOccurred())

		events := make(chan *devicesv1.PairResponse, 8)
		ended := make(chan error, 1)
		go func() {
			for stream.Receive() {
				events <- stream.Msg()
			}
			ended <- stream.Err()
		}()

		var event *devicesv1.PairResponse
		Eventually(events, 5*time.Second).Should(Receive(&event))
		Expect(event.GetCode().GetCode()).ToNot(BeEmpty())

		return event.GetCode().GetCode(), events, ended
	}

	confirmAsAdmin := func(ctx context.Context, code string) error {
		_, err := client.Confirm(ctx, withHeaders(
			&devicesv1.ConfirmPairingRequest{Code: code, Name: "TV"},
			authorizationHeader("Bearer "+adminTokens.Access),
		))

		return err
	}

	pairDevice := func(ctx context.Context, deviceID string) *devicesv1.DeviceTokens {
		GinkgoHelper()

		code, events, ended := openPairing(ctx, deviceID)
		Expect(confirmAsAdmin(ctx, code)).To(Succeed())

		var event *devicesv1.PairResponse
		Eventually(events, 5*time.Second).Should(Receive(&event))
		Expect(event.GetTokens()).ToNot(BeNil())
		Eventually(ended, 5*time.Second).Should(Receive(BeNil()))

		return event.GetTokens()
	}

	// callPair opens a pairing stream and closes it again once the server answers
	callPair := func(ctx context.Context, deviceID string, headers http.Header) error {
		streamCtx, cancel := context.WithCancel(ctx)
		defer cancel()

		req := connect.NewRequest(&devicesv1.PairRequest{})
		req.Header().Set(authentication.DeviceIDHeader, deviceID)
		maps.Copy(req.Header(), headers)
		stream, err := client.Pair(streamCtx, req)
		if err != nil {
			return err
		}
		defer func() {
			cancel()
			_ = stream.Close()
		}()

		if stream.Receive() {
			return nil
		}

		return stream.Err()
	}

	callRefresh := func(ctx context.Context, token string, headers http.Header) error {
		_, err := client.Refresh(ctx, withHeaders(&devicesv1.RefreshDeviceRequest{Token: token}, headers))

		return err
	}

	callConfirm := func(ctx context.Context, code, name string, headers http.Header) error {
		_, err := client.Confirm(ctx, withHeaders(&devicesv1.ConfirmPairingRequest{Code: code, Name: name}, headers))

		return err
	}

	callList := func(ctx context.Context, headers http.Header) error {
		_, err := client.List(ctx, withHeaders(&devicesv1.ListDevicesRequest{}, headers))

		return err
	}

	callAddresses := func(ctx context.Context, headers http.Header) error {
		_, err := client.ListAddresses(ctx, withHeaders(&devicesv1.ListAddressesRequest{}, headers))

		return err
	}

	callRevoke := func(ctx context.Context, id string, headers http.Header) error {
		_, err := client.Revoke(ctx, withHeaders(&devicesv1.RevokeDeviceRequest{Id: id}, headers))

		return err
	}

	callBind := func(ctx context.Context, id, target string, headers http.Header) error {
		_, err := client.Bind(ctx, withHeaders(&devicesv1.BindDeviceRequest{Id: id, Target: target}, headers))

		return err
	}

	procedures := map[string]deviceProcedure{
		"Pair": {
			call: func(ctx context.Context, headers http.Header) error { return callPair(ctx, "tv-new", headers) },
			callInvalid: func(ctx context.Context, headers http.Header) error {
				return callPair(ctx, "../tv", headers)
			},
			invalidRefusal: connect.CodeInvalidArgument,
		},
		"Refresh": {
			call: func(ctx context.Context, headers http.Header) error {
				return callRefresh(ctx, device.GetRefreshToken(), headers)
			},
			callInvalid: func(ctx context.Context, headers http.Header) error {
				return callRefresh(ctx, "", headers)
			},
			invalidRefusal: connect.CodeUnauthenticated,
		},
		"Confirm": {
			adminOnly: true,
			call: func(ctx context.Context, headers http.Header) error {
				return callConfirm(ctx, pendingCode, "TV", headers)
			},
			callInvalid: func(ctx context.Context, headers http.Header) error {
				return callConfirm(ctx, pendingCode, "", headers)
			},
			invalidRefusal: connect.CodeInvalidArgument,
		},
		"List": {
			adminOnly:   true,
			call:        callList,
			callInvalid: callList,
		},
		"ListAddresses": {
			adminOnly:   true,
			call:        callAddresses,
			callInvalid: callAddresses,
		},
		"Revoke": {
			adminOnly: true,
			call:      func(ctx context.Context, headers http.Header) error { return callRevoke(ctx, "tv-1", headers) },
			callInvalid: func(ctx context.Context, headers http.Header) error {
				return callRevoke(ctx, "", headers)
			},
			invalidRefusal: connect.CodeNotFound,
		},
		"Bind": {
			adminOnly: true,
			call: func(ctx context.Context, headers http.Header) error {
				return callBind(ctx, "tv-1", "table", headers)
			},
			callInvalid: func(ctx context.Context, headers http.Header) error {
				return callBind(ctx, "tv-1", "../table", headers)
			},
			invalidRefusal: connect.CodeInvalidArgument,
		},
	}

	// Requests without any credential
	anonymous := []credential{
		{"nothing", func(context.Context) http.Header { return http.Header{} }},
		{"only the device identity headers", func(context.Context) http.Header {
			return http.Header{authentication.DeviceTypeHeader: {"table"}}
		}},
		{"an unrelated cookie", func(context.Context) http.Header { return http.Header{"Cookie": {"theme=dark"}} }},
	}

	// Requests with a credential that isn't accepted
	invalid := []credential{
		{"a bearer token that isn't a JWT", func(context.Context) http.Header { return authorizationHeader("Bearer not.a.jwt") }},
		{"a device token that isn't a JWT", func(context.Context) http.Header { return authorizationHeader("Device not.a.jwt") }},
		{"an unknown authorization scheme", func(context.Context) http.Header { return authorizationHeader("Basic dXNlcjpwYXNz") }},
		{"an empty bearer token", func(context.Context) http.Header { return authorizationHeader("Bearer ") }},
		{"an admin token without a scheme", func(context.Context) http.Header { return authorizationHeader(adminTokens.Access) }},
		{"the refresh token of an admin", func(context.Context) http.Header {
			return authorizationHeader("Bearer " + adminTokens.Refresh)
		}},
		{"an admin token sent as a device token", func(context.Context) http.Header {
			return authorizationHeader("Device " + adminTokens.Access)
		}},
		{"a device token sent as a bearer token", func(context.Context) http.Header {
			return authorizationHeader("Bearer " + device.GetToken())
		}},
		{"a device refresh token", func(context.Context) http.Header {
			return authorizationHeader("Device " + device.GetRefreshToken())
		}},
		{"an admin token of a revoked session", func(ctx context.Context) http.Header {
			tokens := session(ctx, roles.Admin.String())
			_, err := env.jtis.Revoke(ctx, tokens.JTI)
			Expect(err).ShouldNot(HaveOccurred())

			return authorizationHeader("Bearer " + tokens.Access)
		}},
		{"the token of a revoked device", func(ctx context.Context) http.Header {
			tokens := pairDevice(ctx, "tv-revoked")
			Expect(service.Revoke(ctx, "tv-revoked")).To(Succeed())

			return authorizationHeader("Device " + tokens.GetToken())
		}},
		{"an expired admin token", func(ctx context.Context) http.Header {
			original := *env.jwts.Options()
			expired := original
			expired.TokenDuration = -time.Hour
			env.jwts.WithOptions(expired)
			defer env.jwts.WithOptions(original)

			return authorizationHeader("Bearer " + session(ctx, roles.Admin.String()).Access)
		}},
		{"an admin token signed by another server", func(ctx context.Context) http.Header {
			other := newAuthEnv(ctx)
			tokens, err := other.jwts.CreateSession(ctx, other.createUser(ctx, "password", roles.Admin.String()), authentication.GrantPassword)
			Expect(err).ShouldNot(HaveOccurred())

			return authorizationHeader("Bearer " + tokens.Access)
		}},
		{"an invalid access token cookie", func(context.Context) http.Header {
			return http.Header{"Cookie": {accessCookie("not.a.jwt")}}
		}},
		{"an invalid websocket subprotocol token", func(context.Context) http.Header {
			return http.Header{"Sec-Websocket-Protocol": {authentication.WebsocketBearerSubprotocolPrefix + "not.a.jwt"}}
		}},
		{"an invalid device token next to a valid admin token", func(context.Context) http.Header {
			return authorizationHeader("Bearer "+adminTokens.Access, "Device not.a.jwt")
		}},
		{"an unknown scheme next to a valid admin cookie", func(context.Context) http.Header {
			headers := authorizationHeader("Basic dXNlcjpwYXNz")
			headers.Set("Cookie", accessCookie(adminTokens.Access))

			return headers
		}},
	}

	// Requests with a credential that is accepted, of someone who isn't an admin
	notAdmin := []credential{
		{"a user", func(ctx context.Context) http.Header {
			return authorizationHeader("Bearer " + session(ctx, roles.User.String()).Access)
		}},
		{"a viewer", func(ctx context.Context) http.Header {
			return authorizationHeader("Bearer " + session(ctx, roles.Viewer.String()).Access)
		}},
		{"an operator", func(ctx context.Context) http.Header {
			return authorizationHeader("Bearer " + session(ctx, roles.Operator.String()).Access)
		}},
		{"a user without roles", func(ctx context.Context) http.Header {
			return authorizationHeader("Bearer " + session(ctx).Access)
		}},
		{"a user with a cookie", func(ctx context.Context) http.Header {
			return http.Header{"Cookie": {accessCookie(session(ctx, roles.User.String()).Access)}}
		}},
		{"a paired device", func(context.Context) http.Header { return authorizationHeader("Device " + device.GetToken()) }},
		{"a paired device with an admin cookie", func(context.Context) http.Header {
			headers := authorizationHeader("Device " + device.GetToken())
			headers.Set("Cookie", accessCookie(adminTokens.Access))

			return headers
		}},
	}

	admins := []credential{
		{"a bearer token", func(context.Context) http.Header { return authorizationHeader("Bearer " + adminTokens.Access) }},
		{"an access token cookie", func(context.Context) http.Header {
			return http.Header{"Cookie": {accessCookie(adminTokens.Access)}}
		}},
	}

	BeforeEach(func(ctx SpecContext) {
		env = newAuthEnv(ctx)
		repo = repositories.NewDeviceRepository(env.db)
		service = appdevices.NewService(repo, env.jwts, env.jtis, screens.NewScreenManager())

		// The interceptors the server puts in front of the device service
		_, handler := devicesv1connect.NewDeviceServiceHandler(
			grpc.NewDeviceServiceHandler(authentication.NewIdentityResolver(env.jwts), service, addressList{}),
			connect.WithInterceptors(&grpc.LoggingInterceptor{}, grpc.NewAuthenticator(env.jwts)),
		)
		server := httptest.NewServer(handler)
		DeferCleanup(server.Close)
		client = devicesv1connect.NewDeviceServiceClient(server.Client(), server.URL)

		admin := env.createUser(ctx, "password", roles.Admin.String())
		adminID = admin.ID
		tokens, err := env.jwts.CreateSession(ctx, admin, authentication.GrantPassword)
		Expect(err).ShouldNot(HaveOccurred())
		adminTokens = tokens

		device = pairDevice(ctx, "tv-1")
		pendingCode, _, pendingEnded = openPairing(ctx, "tv-pending")
	}, NodeTimeout(15*time.Second))

	It("has specs for every procedure of the service", func() {
		methods := devicesv1.File_devices_v1_devices_proto.Services().ByName("DeviceService").Methods()
		names := make([]string, 0, methods.Len())
		for i := range methods.Len() {
			names = append(names, string(methods.Get(i).Name()))
		}

		Expect(slices.Collect(maps.Keys(procedures))).To(ConsistOf(names))
	})

	It("records which admin confirmed a pairing", func(ctx SpecContext) {
		Expect(confirmAsAdmin(ctx, pendingCode)).To(Succeed())

		paired, err := repo.Get(ctx, "tv-pending")
		Expect(err).ShouldNot(HaveOccurred())
		Expect(paired.PairedBy).To(Equal(adminID))
	}, SpecTimeout(15*time.Second))

	// Sorted, so every run builds the same spec tree
	for _, name := range slices.Sorted(maps.Keys(procedures)) {
		procedure := procedures[name]
		Describe(name, func() {
			It("answers Unauthenticated to a credential that isn't accepted", func(ctx SpecContext) {
				for _, c := range invalid {
					headers := c.headers(ctx)
					Expect(procedure.call(ctx, headers)).To(beRefused(connect.CodeUnauthenticated, refusedMessage), c.name)
					Expect(procedure.callInvalid(ctx, headers)).To(beRefused(connect.CodeUnauthenticated, refusedMessage), c.name)
				}
			}, SpecTimeout(30*time.Second))

			if procedure.adminOnly {
				It("answers Unauthenticated without a credential", func(ctx SpecContext) {
					for _, c := range anonymous {
						headers := c.headers(ctx)
						Expect(procedure.call(ctx, headers)).To(beRefused(connect.CodeUnauthenticated, identityRequired), c.name)
						Expect(procedure.callInvalid(ctx, headers)).To(beRefused(connect.CodeUnauthenticated, identityRequired), c.name)
					}
				}, SpecTimeout(15*time.Second))

				It("answers PermissionDenied to anyone but an admin", func(ctx SpecContext) {
					for _, c := range notAdmin {
						headers := c.headers(ctx)
						Expect(procedure.call(ctx, headers)).To(beRefused(connect.CodePermissionDenied, notAllowed), c.name)
						Expect(procedure.callInvalid(ctx, headers)).To(beRefused(connect.CodePermissionDenied, notAllowed), c.name)
					}
				}, SpecTimeout(15*time.Second))
			} else {
				It("lets anyone through, with or without a credential", func(ctx SpecContext) {
					for _, c := range append(append(append([]credential{}, anonymous...), notAdmin...), admins...) {
						Expect(procedure.call(ctx, c.headers(ctx))).To(Succeed(), c.name)
					}
				}, SpecTimeout(15*time.Second))
			}

			for _, c := range admins {
				It("lets an admin through with "+c.name, func(ctx SpecContext) {
					headers := c.headers(ctx)
					if procedure.invalidRefusal != 0 {
						Expect(procedure.callInvalid(ctx, headers)).To(HaveConnectCode(procedure.invalidRefusal))
					}
					Expect(procedure.call(ctx, headers)).To(Succeed())
				}, SpecTimeout(15*time.Second))
			}

			It("does nothing for a caller it refuses", func(ctx SpecContext) {
				before, err := repo.Get(ctx, "tv-1")
				Expect(err).ShouldNot(HaveOccurred())

				refused := []credential{invalid[0]}
				if procedure.adminOnly {
					refused = append(refused, anonymous[0], notAdmin[0], notAdmin[5])
				}
				for _, c := range refused {
					Expect(procedure.call(ctx, c.headers(ctx))).To(HaveOccurred(), c.name)
				}
				// Had the server started pairing for it, the open stream of that device would end
				Expect(callPair(ctx, "tv-pending", invalid[0].headers(ctx))).To(HaveOccurred())

				after, err := repo.Get(ctx, "tv-1")
				Expect(err).ShouldNot(HaveOccurred())
				Expect(after).To(Equal(before))
				Expect(env.isRevoked(ctx, after.JTI)).To(BeFalse())
				Consistently(pendingEnded, 100*time.Millisecond).ShouldNot(Receive())
				Expect(confirmAsAdmin(ctx, pendingCode)).To(Succeed())
			}, SpecTimeout(15*time.Second))
		})
	}
})
