package util_test

import (
	"time"

	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xrand"
)

func CreateUserID() string {
	return xrand.MustID(36)
}

func CreateUser() *models.User {
	id := CreateUserID()

	return &models.User{
		ID:           id,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
		Username:     "username_" + id,
		Roles:        []string{"user"},
		Campaigns:    []*models.Campaign{},
		Characters:   []*models.Character{},
		PasswordHash: []byte("password12345"),
	}
}

// CreateGM returns a new user with the gm role.
func CreateGM() *models.User {
	user := CreateUser()
	user.Roles = []string{roles.GM.String()}

	return user
}
