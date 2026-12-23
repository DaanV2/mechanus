package initialization

import (
	"context"
)

// InitializeServer creates the admin account when there is none, such as on the first start.
func CheckServerSetup(ctx context.Context, userService UserService) {
	CheckAdminAcount(ctx, userService)
}
