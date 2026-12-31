package users_test

import (
	"context"
	"errors"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/gorm"

	"github.com/DaanV2/mechanus/server/application/services/users"
	"github.com/DaanV2/mechanus/server/engine/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
)

type finder struct{ err error }

func (f *finder) FindByUsername(_ context.Context, username string) (*models.User, error) {
	if f.err != nil {
		return nil, f.err
	}
	hash, err := authentication.HashPassword([]byte("secret"))

	return &models.User{Username: username, PasswordHash: hash}, err
}

var _ = Describe("Authenticator", func() {
	var (
		known         *finder
		authenticator *users.Authenticator
		now           time.Time
	)

	BeforeEach(func() {
		known = &finder{}
		authenticator = users.NewAuthenticator(known)
		now = time.Now()
		authenticator.SetClock(func() time.Time { return now })
	})

	login := func(ctx context.Context, password string) error {
		_, err := authenticator.Authenticate(ctx, "frodo", password)

		return err
	}

	It("accepts the password of the user", func(ctx SpecContext) {
		user, err := authenticator.Authenticate(ctx, "frodo", "secret")
		Expect(err).ToNot(HaveOccurred())
		Expect(user.Username).To(Equal("frodo"))
	})

	It("still compares a password for an unknown user", func(ctx SpecContext) {
		known.err = gorm.ErrRecordNotFound
		compared := 0
		authenticator.SetCompare(func(hash, password []byte) (bool, error) {
			compared++
			Expect(hash).ToNot(BeEmpty())

			return false, nil
		})

		Expect(login(ctx, "secret")).To(MatchError(users.ErrInvalidCredentials))
		Expect(compared).To(Equal(1))
	})

	It("tells a failed lookup apart for the logs only", func(ctx SpecContext) {
		broken := errors.New("database is gone")
		known.err = broken

		err := login(ctx, "secret")
		Expect(err).To(MatchError(users.ErrInvalidCredentials))
		var lookup *users.LookupError
		Expect(errors.As(err, &lookup)).To(BeTrue())
		Expect(lookup.Err).To(Equal(broken))
	})

	It("locks a username out until the window has passed", func(ctx SpecContext) {
		for range users.LoginMaxFailures {
			Expect(login(ctx, "wrong")).To(MatchError(users.ErrInvalidCredentials))
		}
		Expect(login(ctx, "secret")).To(MatchError(users.ErrTooManyLoginAttempts))

		now = now.Add(users.LoginFailureWindow + time.Second)
		Expect(login(ctx, "secret")).To(Succeed())
	})

	It("forgets the failures after a login", func(ctx SpecContext) {
		for range users.LoginMaxFailures - 1 {
			Expect(login(ctx, "wrong")).ToNot(Succeed())
		}
		Expect(login(ctx, "secret")).To(Succeed())
		Expect(login(ctx, "wrong")).To(MatchError(users.ErrInvalidCredentials))
		Expect(login(ctx, "secret")).To(Succeed())
	})
})
