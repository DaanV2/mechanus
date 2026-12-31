package eventapi

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	"github.com/google/uuid"
)

const (
	// Logger logs what happens to the event API.
	Logger logging.Prefixed = "event-api"

	// MaxTokenLifetime is the longest an API token can be valid: 2 years, with the leap day.
	MaxTokenLifetime = 731 * 24 * time.Hour

	maxNameLength = 64
)

var (
	// ErrNameInvalid is returned when a token is given no usable name.
	ErrNameInvalid = errors.New("token name is missing or too long")
	// ErrExpiryInvalid is returned when a token would expire in the past or more than 2 years from now.
	ErrExpiryInvalid = errors.New("a token has to expire, at most 2 years from now")
	// ErrTokenNotFound is returned when there is no token with the ID.
	ErrTokenNotFound = errors.New("api token not found")
	// ErrTokenInvalid is returned when a credential is not an API token that is accepted.
	ErrTokenInvalid = errors.New("api token is invalid, expired or revoked")
)

// Token is an API token as it is stored, without the credential itself.
type Token struct {
	ID        string
	Name      string
	Scopes    Scopes
	CreatedAt time.Time
	ExpiresAt time.Time
}

// Tokens creates, checks and revokes the API tokens.
type Tokens struct {
	repo *repositories.APITokenRepository
	jwts *authentication.JWTService
	jtis *authentication.JTIService
	hub  *Hub
}

// NewTokens creates a new Tokens service. The hub is told to disconnect a token that is revoked.
func NewTokens(repo *repositories.APITokenRepository, jwts *authentication.JWTService, jtis *authentication.JTIService, hub *Hub) *Tokens {
	return &Tokens{repo: repo, jwts: jwts, jtis: jtis, hub: hub}
}

// Create creates a token on behalf of the admin and returns the credential, which is not stored.
func (t *Tokens) Create(ctx context.Context, name string, scopes []string, expiresAt time.Time, createdBy string) (Token, string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > maxNameLength {
		return Token{}, "", ErrNameInvalid
	}
	parsed, err := ParseScopes(scopes)
	if err != nil {
		return Token{}, "", err
	}
	if lifetime := time.Until(expiresAt); lifetime <= 0 || lifetime > MaxTokenLifetime {
		return Token{}, "", ErrExpiryInvalid
	}

	// The row comes first: it sets the ID, which is the subject of the token
	model := &models.APIToken{Name: name, Scopes: parsed.String(), CreatedBy: createdBy, ExpiresAt: expiresAt}
	model.ID = uuid.NewString()
	if err := t.repo.Create(ctx, model); err != nil {
		return Token{}, "", fmt.Errorf("error storing the api token: %w", err)
	}
	credential, jti, err := t.jwts.CreateAPIToken(ctx, model.ID, name, expiresAt)
	if err == nil {
		model.JTI = jti
		err = t.repo.Update(ctx, model)
	}
	if err != nil {
		return Token{}, "", errors.Join(fmt.Errorf("error signing the api token: %w", err), t.repo.Delete(ctx, model.ID))
	}
	Logger.From(ctx).Info("created api token", "tokenId", model.ID, "name", name, "scopes", parsed.String(), "expiresAt", expiresAt, "createdBy", createdBy)

	return toToken(model), credential, nil
}

// List returns every token, oldest first.
func (t *Tokens) List(ctx context.Context) ([]Token, error) {
	list, err := t.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("error listing the api tokens: %w", err)
	}
	result := make([]Token, 0, len(list))
	for i := range list {
		result = append(result, toToken(&list[i]))
	}

	return result, nil
}

// Revoke deletes the token, and closes its connections.
func (t *Tokens) Revoke(ctx context.Context, id, revokedBy string) error {
	model, err := t.get(ctx, id)
	if err != nil {
		return err
	}
	if _, err := t.jtis.Revoke(ctx, model.JTI); err != nil {
		return fmt.Errorf("error revoking the session of the api token: %w", err)
	}
	if err := t.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("error deleting the api token: %w", err)
	}
	t.hub.Disconnect(id)
	Logger.From(ctx).Info("revoked api token", "tokenId", id, "name", model.Name, "revokedBy", revokedBy)

	return nil
}

// Authenticate returns the token the credential belongs to, and when it expires. The error wraps [ErrTokenInvalid]
// when the credential isn't accepted, a user or device token included.
func (t *Tokens) Authenticate(ctx context.Context, credential string) (Token, error) {
	jwt, err := t.jwts.Validate(ctx, credential)
	if err != nil {
		return Token{}, fmt.Errorf("%w: %w", ErrTokenInvalid, err)
	}
	claims, ok := authentication.GetClaims(jwt.Claims)
	if !ok || claims.Scope != authentication.ScopeAPI {
		return Token{}, fmt.Errorf("%w: not an api token", ErrTokenInvalid)
	}
	model, err := t.get(ctx, claims.User.ID)
	if errors.Is(err, ErrTokenNotFound) {
		return Token{}, fmt.Errorf("%w: %w", ErrTokenInvalid, err)
	} else if err != nil {
		return Token{}, err
	}

	return toToken(model), nil
}

func (t *Tokens) get(ctx context.Context, id string) (*models.APIToken, error) {
	model, err := t.repo.Get(ctx, id)
	if persistence.IsNotExist(err) {
		return nil, ErrTokenNotFound
	} else if err != nil {
		return nil, fmt.Errorf("error reading the api token: %w", err)
	}

	return model, nil
}

func toToken(m *models.APIToken) Token {
	return Token{ID: m.ID, Name: m.Name, Scopes: strings.Fields(m.Scopes), CreatedAt: m.CreatedAt, ExpiresAt: m.ExpiresAt}
}
