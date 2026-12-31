package grpc_test

import (
	"context"
	"strings"
	"time"

	"connectrpc.com/connect"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	appdevices "github.com/DaanV2/mechanus/server/application/services/devices"
	"github.com/DaanV2/mechanus/server/application/services/invites"
	appusers "github.com/DaanV2/mechanus/server/application/services/users"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/grpc"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens"
	devicesv1 "github.com/DaanV2/mechanus/server/proto/devices/v1"
	usersv1 "github.com/DaanV2/mechanus/server/proto/users/v1"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
)

var _ = Describe("Logging a failed call", func() {
	const password = "correct horse battery staple"

	var (
		env   *authEnv
		users *grpc.UserServiceHandler
		admin *models.User
	)

	BeforeEach(func(ctx SpecContext) {
		env = newAuthEnv(ctx)
		users = grpc.NewUserServiceHandler(env.users, grpc.UserServiceOptions{})
		admin = env.createUser(ctx, password, "admin")
	})

	dropTable := func(ctx context.Context, model any) {
		GinkgoHelper()
		Expect(env.db.WithContext(ctx).Migrator().DropTable(model)).To(Succeed())
	}

	// bearer returns a request of the message with a token of the scope, for the admin.
	bearer := func(ctx context.Context, req connect.AnyRequest, scope string) {
		GinkgoHelper()
		token, err := env.jwts.Create(ctx, admin, authentication.GrantPassword, scope)
		Expect(err).ToNot(HaveOccurred())
		req.Header().Set("Authorization", "Bearer "+token)
	}

	level := func(level string) OmegaMatcher { return HaveKeyWithValue("level", level) }

	Describe("who made it", func() {
		It("is on the line once, as userId and userName", func(ctx SpecContext) {
			logCtx, logs := util_test.CaptureLogs(ctx)
			req := connect.NewRequest(&usersv1.SetRolesRequest{Id: "nobody", Roles: []string{"user"}})
			bearer(ctx, req, authentication.ScopeAll)

			err := util_test.Call(logCtx, users.SetRoles, req, grpc.NewAuthenticator(env.jwts), &grpc.LoggingInterceptor{})

			Expect(err).To(HaveConnectCode(connect.CodeNotFound))
			Expect(logs.Lines()).To(ConsistOf(And(
				HaveKeyWithValue("userId", admin.ID),
				HaveKeyWithValue("userName", admin.Username),
				Not(HaveKey("user.id")),
			)))
			Expect(strings.Count(logs.String(), `"userId"`)).To(Equal(1))
		})

		It("isn't claimed by a token that was refused", func(ctx SpecContext) {
			logCtx, logs := util_test.CaptureLogs(ctx)
			req := connect.NewRequest(&usersv1.ListUsersRequest{})
			bearer(ctx, req, authentication.ScopeRefresh)

			err := util_test.Call(logCtx, users.List, req, grpc.NewAuthenticator(env.jwts), &grpc.LoggingInterceptor{})

			Expect(err).To(HaveOccurred())
			Expect(logs.Lines()).To(ConsistOf(And(HaveKeyWithValue("tokenUserId", admin.ID), Not(HaveKey("userId")))))
		})
	})

	It("logs a failed list of users once", func(ctx SpecContext) {
		adminCtx, _ := env.loginAs(ctx, admin)
		dropTable(ctx, &models.User{})
		logCtx, logs := util_test.CaptureLogs(adminCtx)

		err := util_test.Call(logCtx, users.List, connect.NewRequest(&usersv1.ListUsersRequest{}), &grpc.LoggingInterceptor{})

		Expect(err).To(HaveConnectCode(connect.CodeInternal))
		Expect(logs.Lines()).To(ConsistOf(level("error")))
	})

	It("keeps the cause of a password change that is answered as not found", func(ctx SpecContext) {
		adminCtx, _ := env.loginAs(ctx, admin)
		dropTable(ctx, &models.User{})
		logCtx, logs := util_test.CaptureLogs(adminCtx)
		req := connect.NewRequest(&usersv1.ChangePasswordRequest{CurrentPassword: password, NewPassword: password})

		err := util_test.Call(logCtx, users.ChangePassword, req, &grpc.LoggingInterceptor{})

		Expect(err).To(HaveConnectCode(connect.CodeNotFound))
		Expect(logs.Lines()).To(ConsistOf(level("error"), level("info")))
	})

	It("keeps the cause of a refresh that is answered as unauthenticated", func(ctx SpecContext) {
		handler := grpc.NewLoginServiceHandler(appusers.NewAuthenticator(env.users), env.users, env.jwts, env.jtis)
		tokens, err := env.jwts.CreateSession(ctx, admin, authentication.GrantPassword)
		Expect(err).ToNot(HaveOccurred())
		dropTable(ctx, &models.User{})
		logCtx, logs := util_test.CaptureLogs(ctx)
		req := connect.NewRequest(&usersv1.RefreshTokenRequest{Token: tokens.Refresh})

		err = util_test.Call(logCtx, handler.Refresh, req, &grpc.LoggingInterceptor{})

		Expect(err).To(HaveConnectCode(connect.CodeUnauthenticated))
		Expect(logs.Lines()).To(ContainElement(And(level("error"), HaveKeyWithValue("accountId", admin.ID))))
	})

	It("logs a failed invite call once", func(ctx SpecContext) {
		handler := grpc.NewInviteServiceHandler(invites.NewService(repositories.NewInviteRepository(env.db), env.users,
			campaigns.NewService(repositories.NewCampaignRepository(env.db), &appevents.CampaignEvents{}), time.Hour))
		adminCtx, _ := env.loginAs(ctx, admin)
		dropTable(ctx, &models.Invite{})
		interceptor := &grpc.LoggingInterceptor{}

		calls := map[string]func(context.Context) error{
			"create": func(ctx context.Context) error {
				return util_test.Call(ctx, handler.Create, connect.NewRequest(&usersv1.CreateInviteRequest{}), interceptor)
			},
			"list": func(ctx context.Context) error {
				return util_test.Call(ctx, handler.List, connect.NewRequest(&usersv1.ListInvitesRequest{}), interceptor)
			},
			"revoke": func(ctx context.Context) error {
				return util_test.Call(ctx, handler.Revoke, connect.NewRequest(&usersv1.RevokeInviteRequest{Id: "invite"}), interceptor)
			},
			"check": func(ctx context.Context) error {
				return util_test.Call(ctx, handler.Check, connect.NewRequest(&usersv1.CheckInviteRequest{Id: "invite"}), interceptor)
			},
		}
		for name, call := range calls {
			logCtx, logs := util_test.CaptureLogs(adminCtx)

			Expect(call(logCtx)).To(HaveConnectCode(connect.CodeInternal), name)
			Expect(logs.Lines()).To(ConsistOf(level("error")), name)
		}
	})

	It("logs a failed device call once", func(ctx SpecContext) {
		service := appdevices.NewService(repositories.NewDeviceRepository(env.db), env.jwts, env.jtis, screens.NewScreenManager())
		handler := grpc.NewDeviceServiceHandler(authentication.NewIdentityResolver(env.jwts), service, addressList{})
		req := connect.NewRequest(&devicesv1.ListDevicesRequest{})
		bearer(ctx, req, authentication.ScopeAll)
		dropTable(ctx, &models.Device{})
		logCtx, logs := util_test.CaptureLogs(ctx)

		err := util_test.Call(logCtx, handler.List, req, &grpc.LoggingInterceptor{})

		Expect(err).To(HaveConnectCode(connect.CodeInternal))
		Expect(logs.Lines()).To(ConsistOf(level("error")))
	})
})
