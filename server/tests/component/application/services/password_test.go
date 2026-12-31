package services_test

import (
	"context"
	"errors"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/DaanV2/mechanus/server/application/services/users"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
)

// revoker records which sessions are kept, and fails with err.
type revoker struct {
	kept []string
	err  error
}

func (r *revoker) RevokeUser(_ context.Context, _ string, except ...string) (int64, error) {
	r.kept = except

	return 2, r.err
}

var _ = Describe("a password change", func() {
	var (
		sessions *revoker
		service  *users.Service
		user     *models.User
	)

	BeforeEach(func(ctx SpecContext) {
		sessions = &revoker{}
		service = users.NewService(repositories.NewUserRepository(util_test.CreateDatabase(ctx)), sessions)
		user = &models.User{Username: "frodo"}
		Expect(service.Create(ctx, user, []byte("the-one-ring"))).To(Succeed())
	})

	It("keeps the session that made it, and a reset keeps none", func(ctx SpecContext) {
		Expect(service.ChangePassword(ctx, user.ID, "mine", "sting")).To(BeEquivalentTo(2))
		Expect(sessions.kept).To(Equal([]string{"mine"}))
		Expect(service.CheckPassword(ctx, user.ID, "sting")).To(Succeed())
		Expect(service.CheckPassword(ctx, user.ID, "the-one-ring")).To(MatchError(users.ErrWrongPassword))

		Expect(service.ResetPassword(ctx, user.ID, "glamdring")).To(BeEquivalentTo(2))
		Expect(sessions.kept).To(BeEmpty())
	})

	It("tells a failed sign out apart, with the password changed", func(ctx SpecContext) {
		sessions.err = errors.New("no database")

		_, err := service.ResetPassword(ctx, user.ID, "sting")
		var revokeErr *users.SessionRevokeError
		Expect(errors.As(err, &revokeErr)).To(BeTrue())
		Expect(err).To(MatchError(sessions.err))
		Expect(service.CheckPassword(ctx, user.ID, "sting")).To(Succeed())
	})
})
