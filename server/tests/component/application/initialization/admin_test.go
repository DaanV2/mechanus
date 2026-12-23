package initialization_test

import (
	"bytes"
	"context"
	"regexp"

	"github.com/DaanV2/mechanus/server/application/initialization"
	"github.com/DaanV2/mechanus/server/application/services/users"
	"github.com/DaanV2/mechanus/server/engine/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
	"github.com/charmbracelet/log"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/viper"
)

var _ = Describe("CheckAdminAcount", func() {
	var (
		service *users.Service
		console *bytes.Buffer
	)

	configure := func(username, password string) {
		viper.Set(initialization.AdminUsernameFlag.Name(), username)
		viper.Set(initialization.AdminPasswordFlag.Name(), password)
	}

	createUser := func(ctx context.Context, username string, roles ...string) *models.User {
		GinkgoHelper()

		user := &models.User{Username: username, Roles: roles, PasswordHash: []byte("the-one-ring")}
		Expect(service.Create(ctx, user)).To(Succeed())

		return user
	}

	allUsers := func(ctx context.Context) []*models.User {
		GinkgoHelper()

		found, err := service.Find(ctx, &models.User{})
		Expect(err).ToNot(HaveOccurred())

		return found
	}

	expectPassword := func(user *models.User, password string) {
		GinkgoHelper()

		ok, err := authentication.ComparePassword(user.PasswordHash, []byte(password))
		Expect(err).ToNot(HaveOccurred())
		Expect(ok).To(BeTrue(), "the password should match the stored hash")
	}

	BeforeEach(func(setupCtx SpecContext) {
		service = users.NewService(repositories.NewUserRepository(util_test.CreateDatabase(setupCtx)))

		// The settings are global: start and end every spec without any
		configure("", "")
		DeferCleanup(configure, "", "")

		oldLogger := log.Default()
		DeferCleanup(func() { log.SetDefault(oldLogger) })
		console = &bytes.Buffer{}
		log.SetDefault(log.New(console))
	})

	Context("without any users", func() {
		It("creates an admin with a generated password, printed on the console", func(ctx SpecContext) {
			initialization.CheckAdminAcount(ctx, service)

			found := allUsers(ctx)
			Expect(found).To(HaveLen(1))
			Expect(found[0].Username).To(Equal("admin"))
			Expect(found[0].GetRoles()).To(ConsistOf("admin"))

			printed := regexp.MustCompile(`password: (\S+)`).FindStringSubmatch(console.String())
			Expect(printed).To(HaveLen(2), "the console should show the password")
			expectPassword(found[0], printed[1])
		})

		It("creates the admin with the configured username and password", func(ctx SpecContext) {
			configure("gandalf", "you-shall-not-pass")

			initialization.CheckAdminAcount(ctx, service)

			found := allUsers(ctx)
			Expect(found).To(HaveLen(1))
			Expect(found[0].Username).To(Equal("gandalf"))
			Expect(found[0].GetRoles()).To(ConsistOf("admin"))
			expectPassword(found[0], "you-shall-not-pass")
		})

		It("keeps the admin it created when checked again", func(ctx SpecContext) {
			initialization.CheckAdminAcount(ctx, service)
			before := allUsers(ctx)
			Expect(before).To(HaveLen(1))
			console.Reset()

			By("starting again with another configured account")
			configure("saruman", "another-password")
			initialization.CheckAdminAcount(ctx, service)

			after := allUsers(ctx)
			Expect(after).To(HaveLen(1))
			Expect(after[0].ID).To(Equal(before[0].ID))
			Expect(after[0].PasswordHash).To(Equal(before[0].PasswordHash))
			Expect(console.String()).ToNot(ContainSubstring("password"))
		})
	})

	DescribeTable("creates nothing when there is an admin already",
		func(ctx SpecContext, roles []string) {
			admin := createUser(ctx, "elrond", roles...)

			initialization.CheckAdminAcount(ctx, service)

			found := allUsers(ctx)
			Expect(found).To(HaveLen(1))
			Expect(found[0].ID).To(Equal(admin.ID))
		},
		Entry("with only the admin role", []string{"admin"}),
		Entry("with other roles too", []string{"gm", "admin"}),
	)

	It("creates an admin when the existing users aren't admins", func(ctx SpecContext) {
		createUser(ctx, "frodo", "user")

		initialization.CheckAdminAcount(ctx, service)

		Expect(allUsers(ctx)).To(ContainElement(And(
			HaveField("Username", "admin"),
			HaveField("Roles", ConsistOf("admin")),
		)))
	})

	It("leaves a user alone who isn't an admin but has the admin's username", func(ctx SpecContext) {
		user := createUser(ctx, "admin", "user")

		initialization.CheckAdminAcount(ctx, service)

		found := allUsers(ctx)
		Expect(found).To(HaveLen(1))
		Expect(found[0].ID).To(Equal(user.ID))
		Expect(found[0].GetRoles()).To(ConsistOf("user"))
		Expect(found[0].PasswordHash).To(Equal(user.PasswordHash))
		Expect(console.String()).To(ContainSubstring("initialize.admin.username"))
	})
})
