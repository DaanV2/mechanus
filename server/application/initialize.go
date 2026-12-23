package application

import (
	"context"

	"github.com/DaanV2/mechanus/server/application/services/users"
	"github.com/DaanV2/mechanus/server/infrastructure/config"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/xgorm"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xstrings"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

var (
	// InitializeConfig is the configuration object for server initialization settings.
	InitializeConfig = config.New("initialize")
	// AdminUsernameFlag is the configuration key for the admin username.
	AdminUsernameFlag = InitializeConfig.String("initialize.admin.username", "", "The admin username to use when initializing")
	// AdminPasswordFlag is the configuration key for the admin password.
	AdminPasswordFlag = InitializeConfig.String("initialize.admin.password", "", "The admin password to use when initializing")
)

// InitializeServer creates the admin account when there is none, such as on the first start.
func InitializeServer(ctx context.Context, userService *users.Service) {
	ctx = xgorm.WithPrefix(ctx, "checks")

	// Is there an admin account?
	admins, err := userService.Find(ctx, &models.User{Roles: pq.StringArray{"admin"}})
	if err != nil {
		logging.From(ctx).Fatal("error attempting to check if there is an admin account", "error", err)
	}
	if len(admins) == 0 {
		password := xstrings.FirstNotEmpty(AdminPasswordFlag.Value(), uuid.NewString())
		admin := models.User{
			Username:     xstrings.FirstNotEmpty(AdminUsernameFlag.Value(), "admin"),
			PasswordHash: []byte(password),
			Roles:        pq.StringArray{"admin"},
		}
		if err := userService.Create(ctx, &admin); err != nil {
			logging.From(ctx).Fatal("couldn't create admin account", "error", err)
		}

		logging.From(ctx).Info("created the admin account", "accountId", admin.ID, "username", admin.Username)
		// Console only: the password must not end up in the exported logs
		logging.Console().Warnf("!!!! Create admin account, will only output this once !!!!\nusername: %s\npassword: %s", admin.Username, password)
	}
}
