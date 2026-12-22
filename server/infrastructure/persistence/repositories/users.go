package repositories

import (
	"context"

	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
)

const (
	UserLogger logging.Prefixed = "users"
)

// UserRepository provides database operations for users.
type UserRepository struct {
	db *persistence.DB
}

// NewUserRepository creates a new user repository with the provided database.
func NewUserRepository(db *persistence.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

// Get looks up the user by the given id
func (repo *UserRepository) Get(ctx context.Context, userId string) (*models.User, error) {
	logger := UserLogger.From(ctx, "accountId", userId)
	logger.Debug("Getting user by id")

	var user models.User

	tx := repo.db.WithContext(ctx).First(&user, "id = ?", userId)
	if tx.Error != nil {
		return nil, tx.Error
	}

	return &user, nil
}

// FindByUsername retrieve the given user by its name, instead of id.
func (repo *UserRepository) FindByUsername(ctx context.Context, username string) (*models.User, error) {
	logger := UserLogger.From(ctx, "username", username)
	logger.Debug("Getting user by username")

	var user models.User

	tx := repo.db.WithContext(ctx).First(&user, "username = ?", username)
	if tx.Error != nil {
		return nil, tx.Error
	}

	return &user, nil
}

// Create makes a new entry in the database, assumes the password is set in the PasswordHash field as plain bytes, will hash that field first
// It updates the user with the new password hash and sets the ID to a new UUID
func (repo *UserRepository) Create(ctx context.Context, user *models.User) error {
	logger := UserLogger.From(ctx, "username", user.Username)
	logger.Debug("Creating user")

	tx := repo.db.WithContext(ctx).Create(user)

	return tx.Error
}

// Update updates a user in the database, omitting username, password hash, and ID.
func (repo *UserRepository) Update(ctx context.Context, user *models.User) error {
	logger := UserLogger.From(ctx, "accountId", user.ID)
	logger.Debug("updating user")

	tx := repo.db.WithContext(ctx).
		Omit("username", "password_hash", "id").
		Updates(user)

	return tx.Error
}

// UpdatePassword will apply the given model to the database, but only on the password field
func (repo *UserRepository) UpdatePassword(ctx context.Context, user *models.User) error {
	logger := UserLogger.From(ctx, "accountId", user.ID)
	logger.Debug("updating password")

	tx := repo.db.WithContext(ctx).
		Select("password_hash").
		Updates(user)

	return tx.Error
}

// Find searches for users matching the provided query criteria.
func (repo *UserRepository) Find(ctx context.Context, queries *models.User) ([]*models.User, error) {
	logger := UserLogger.From(ctx)
	logger.Debug("querying users")
	var users []*models.User

	tx := repo.db.WithContext(ctx).
		Model(queries).
		Find(&users)

	return users, tx.Error
}

// Names returns the names of the users by their ID, deleted users included.
func (repo *UserRepository) Names(ctx context.Context, ids []string) (map[string]string, error) {
	names := make(map[string]string, len(ids))
	if len(ids) == 0 {
		return names, nil
	}

	var users []*models.User
	if err := repo.db.WithContext(ctx).Unscoped().Select("id", "username").Find(&users, "id IN ?", ids).Error; err != nil {
		return nil, err
	}
	for _, u := range users {
		names[u.ID] = u.Username
	}

	return names, nil
}
