package initialization

import (
	"context"
	"errors"
	"slices"

	"github.com/DaanV2/mechanus/server/application/services/users"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/infrastructure/config"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/xgorm"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xstrings"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

var (
	// Config is the configuration object for server initialization settings.
	Config = config.New("initialize")
	// AdminUsernameFlag is the configuration key for the admin username.
	AdminUsernameFlag = Config.String("initialize.admin.username", "", "The admin username to use when initializing")
	// AdminPasswordFlag is the configuration key for the admin password.
	AdminPasswordFlag = Config.String("initialize.admin.password", "", "The admin password to use when initializing")
)

type UserService interface {
	Find(ctx context.Context, queries *models.User) ([]*models.User, error)
	Create(ctx context.Context, user *models.User) error
}

// CheckAdminAcount creates an admin account when none of the users is an admin.
func CheckAdminAcount(ctx context.Context, userService UserService) {
	ctx = xgorm.WithPrefix(ctx, "adminaccount")

	// Is there an admin account?
	// Find does not filter on roles, so look for the admin role in all the users
	accounts, err := userService.Find(ctx, &models.User{})
	if err != nil {
		logging.From(ctx).Fatal("error attempting to check if there is an admin account", "error", err)
	}
	if slices.ContainsFunc(accounts, isAdmin) {
		return
	}

	AdminAccount(ctx, userService)
}

func isAdmin(user *models.User) bool {
	return roles.GrantsHasRole(user, roles.Admin)
}

// AdminAccount creates the admin account from the settings, with a generated password when none is set.
// When its username belongs to an existing user, that user is left alone and no account is created.
func AdminAccount(ctx context.Context, userService UserService) {
	password := xstrings.FirstNotEmpty(AdminPasswordFlag.Value(), uuid.NewString())
	admin := models.User{
		Username:     xstrings.FirstNotEmpty(AdminUsernameFlag.Value(), "admin"),
		PasswordHash: []byte(password),
		Roles:        pq.StringArray{roles.Admin.String()},
	}
	err := userService.Create(ctx, &admin)
	if errors.Is(err, users.ErrUserAlreadyExists) {
		logging.From(ctx).Error("there is no admin account, and its username is taken by a user who isn't an admin: "+
			"set another one with "+AdminUsernameFlag.Name()+" and restart", "username", admin.Username)

		return
	}
	if err != nil {
		logging.From(ctx).Fatal("couldn't create admin account", "error", err)
	}

	logging.From(ctx).Info("created the admin account", "accountId", admin.ID, "username", admin.Username)
	// Console only: the password must not end up in the exported logs
	logging.Console().Warnf("!!!! Create admin account, will only output this once !!!!\nusername: %s\npassword: %s", admin.Username, password)
}
