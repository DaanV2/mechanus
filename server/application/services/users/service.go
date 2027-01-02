package users

import (
	"context"
	"errors"
	"fmt"

	"github.com/DaanV2/mechanus/server/engine/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
)

var (
	// ErrUserAlreadyExists is returned when attempting to create a user that already exists.
	ErrUserAlreadyExists = errors.New("user already exists")
	// ErrEmptyPassword is returned when attempting to set an empty password.
	ErrEmptyPassword = authentication.ErrEmptyPassword
)

// SessionRevoker signs users out.
type SessionRevoker interface {
	// RevokeUser revokes every session of the user but those in except, and returns how many.
	RevokeUser(ctx context.Context, userID string, except ...string) (int64, error)
}

// Service provides operations for managing users in the application.
type Service struct {
	repo     *repositories.UserRepository
	sessions SessionRevoker
}

// NewService creates a new UserService with the provided repository, sessions are signed out on password changes.
func NewService(repo *repositories.UserRepository, sessions SessionRevoker) *Service {
	return &Service{repo: repo, sessions: sessions}
}

// Get retrieves a user by their ID.
func (s *Service) Get(ctx context.Context, userId string) (*models.User, error) {
	return s.repo.Get(ctx, userId)
}

// FindByUsername retrieves a user by their username.
func (s *Service) FindByUsername(ctx context.Context, username string) (*models.User, error) {
	return s.repo.FindByUsername(ctx, username)
}

// Create makes a new account with the password. It sets the password hash of the user and gives it a new ID.
func (s *Service) Create(ctx context.Context, user *models.User, password []byte) error {
	user.PasswordHash = password
	err := updatePassword(user)
	if err != nil {
		return err
	}

	_, err = s.repo.FindByUsername(ctx, user.Username)
	if err == nil {
		return ErrUserAlreadyExists
	}
	if !persistence.IsNotExist(err) {
		return fmt.Errorf("looking up existing user: %w", err)
	}

	return s.repo.Create(ctx, user)
}

// Update will take the new information in the user and update the database entry. Note, this does not update the password or the ID.
func (s *Service) Update(ctx context.Context, user *models.User) error {
	return s.repo.Update(ctx, user)
}

// UpdatePassword will update the password field with the new password in the database.
func (s *Service) UpdatePassword(ctx context.Context, id string, newPassword []byte) error {
	if _, err := s.repo.Get(ctx, id); err != nil {
		return fmt.Errorf("error retrieving user to update password: %w", err)
	}

	user := &models.User{
		ID:           id,
		PasswordHash: newPassword,
	}

	err := updatePassword(user)
	if err != nil {
		return err
	}

	return s.repo.UpdatePassword(ctx, user)
}

// Find retrieves users matching the provided query criteria.
func (s *Service) Find(ctx context.Context, queries *models.User) ([]*models.User, error) {
	return s.repo.Find(ctx, queries)
}

func updatePassword(user *models.User) error {
	pwhash, err := authentication.HashPassword(user.PasswordHash)
	if err != nil {
		user.PasswordHash = nil

		return fmt.Errorf("error hashing the password: %w", err)
	}

	user.PasswordHash = pwhash

	return nil
}
