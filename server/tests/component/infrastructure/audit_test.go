package infrastructure_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/application/services/audit"
	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/application/services/characters"
	"github.com/DaanV2/mechanus/server/application/services/eventapi"
	"github.com/DaanV2/mechanus/server/application/services/journals"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/application/services/updates"
	"github.com/DaanV2/mechanus/server/components"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/auditlog"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/scenestore"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
)

var _ = Describe("The audit log of a campaign", func() {
	var (
		dir      string
		camps    *campaigns.Service
		chars    *characters.Service
		journal  *journals.Service
		scene    *appscenes.SceneService
		messages *eventapi.Messages
		gm       *models.User
		campaign *models.Campaign
	)

	as := func(ctx context.Context, user *models.User) context.Context {
		claims := &authentication.JWTClaims{User: authentication.JWTUser{ID: user.ID, Name: user.Username}}

		return authentication.ContextWithJWT(ctx, claims, true)
	}
	// entries reads the log of the campaign, as "actor action name"
	entries := func(campaignID string) []string {
		GinkgoHelper()
		files, err := filepath.Glob(filepath.Join(dir, campaignID, "logs", "*.log"))
		Expect(err).ToNot(HaveOccurred())
		var result []string
		for _, file := range files {
			data, err := os.ReadFile(file) //nolint:gosec // A folder of the test
			Expect(err).ToNot(HaveOccurred())
			for line := range strings.SplitSeq(strings.TrimSpace(string(data)), "\n") {
				var e audit.Entry
				Expect(json.Unmarshal([]byte(line), &e)).To(Succeed())
				name := e.Name
				if name == "" {
					name = strings.TrimSuffix(e.ID+"/"+e.Variant, "/")
				}
				if e.Text != "" {
					name = e.Text
				}
				if strings.HasPrefix(e.Action, "campaign.play_") {
					name = ""
				}
				result = append(result, strings.TrimSpace(e.Actor.Name+" "+e.Action+" "+name))
			}
		}

		return result
	}

	BeforeEach(func(ctx SpecContext) {
		dir = GinkgoT().TempDir()
		db := util_test.CreateDatabase(ctx)
		userRepo := repositories.NewUserRepository(db)
		bus := appevents.NewEventBus()
		camps = campaigns.NewService(repositories.NewCampaignRepository(db), bus.Campaigns)
		chars = characters.NewService(repositories.NewCharacterRepository(db), bus.Characters, nil)
		journal = journals.NewService(repositories.NewJournalRepository(db), userRepo, bus.Journals)
		configs, _ := util_test.CreateConfigStore(ctx, devices.NewRoom(scenestore.RoomID, "Living room"),
			&scenes.Config{ID: "cave", Variants: []scenes.Variant{{ID: "night"}}})
		states, err := scenestore.NewDBStateStore(db)
		Expect(err).ToNot(HaveOccurred())
		session := appscenes.NewSessionHandler(states, bus.Sessions)
		scene = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configs,
			States:     states,
			Sessions:   session,
			Events:     bus.Scenes,
			Composer:   appscenes.NewComposer(journal, camps, chars, camps, chars),
			Dispatcher: appscenes.NewDispatcher(configs, nil),
		})
		autosaver := appscenes.NewAutosaver(scene, appscenes.DefaultSaveDelay)
		DeferCleanup(autosaver.BeforeShutdown)
		messages = eventapi.NewMessages(bus.Messages, session)
		components.ConnectEvents(bus, updates.NewService(time.Millisecond), scene, autosaver, eventapi.NewHub(),
			audit.NewLog(auditlog.NewWriter(dir, auditlog.MaxFileSize)))

		gm = util_test.CreateUser()
		gm.Username = "Anna"
		Expect(userRepo.Create(ctx, gm)).To(Succeed())
		asGM := as(ctx, gm)
		campaign = &models.Campaign{Name: "Fellowship"}
		Expect(camps.CreateWithUser(asGM, campaign, gm)).To(Succeed())
	})

	It("lists the changes of the content, also of what was deleted", func(ctx SpecContext) {
		asGM := as(ctx, gm)
		entry := &models.JournalEntry{CampaignID: campaign.ID, Title: "The map", Text: "A secret"}
		Expect(journal.CreateEntry(asGM, entry)).To(Succeed())
		Expect(journal.SetEntryHidden(asGM, entry, true)).To(Succeed())
		Expect(journal.CreateNote(asGM, entry, &models.JournalNote{AuthorID: gm.ID, Text: "mine"})).To(Succeed())
		Expect(journal.DeleteEntry(asGM, entry)).To(Succeed())
		character := &models.Character{CampaignID: campaign.ID, OwnerID: gm.ID, Name: "Frodo"}
		Expect(chars.Create(asGM, character)).To(Succeed())
		Expect(chars.Rename(asGM, character.ID, "Sam")).To(Succeed())
		Expect(chars.Delete(asGM, character.ID)).To(Succeed())
		Expect(camps.SetDefinitions(asGM, campaign.ID, scenes.Definitions{})).To(Succeed())
		Expect(camps.Delete(asGM, campaign.ID)).To(Succeed())

		Expect(entries(campaign.ID)).To(Equal([]string{
			"Anna campaign.created Fellowship",
			"Anna campaign.member_added Anna",
			"Anna journal_entry.created The map",
			"Anna journal_entry.hidden The map",
			"Anna journal_entry.deleted The map",
			"Anna character.created Frodo",
			"Anna character.renamed Sam",
			"Anna character.deleted Sam",
			"Anna campaign.updated Fellowship",
			"Anna campaign.deleted Fellowship",
		}))
	})

	It("lists the scene changes and messages of a campaign while it is played", func(ctx SpecContext) {
		asGM := as(ctx, gm)
		Expect(messages.Send(ctx, &eventapi.Token{Name: "fog machine"}, "too early")).To(Succeed())
		_, err := scene.SwitchCampaign(asGM, campaign.ID)
		Expect(err).ToNot(HaveOccurred())
		_, err = scene.Activate(asGM, "cave", "")
		Expect(err).ToNot(HaveOccurred())
		_, err = scene.SetVariant(asGM, "night")
		Expect(err).ToNot(HaveOccurred())
		Expect(messages.Send(ctx, &eventapi.Token{Name: "fog machine"}, "empty")).To(Succeed())
		_, err = scene.SwitchCampaign(asGM, "")
		Expect(err).ToNot(HaveOccurred())

		Expect(entries(campaign.ID)[2:]).To(Equal([]string{
			"Anna campaign.play_started",
			"Anna scene.activated cave",
			"Anna scene.variant_changed cave/night",
			"fog machine message.received empty",
			"Anna campaign.play_stopped",
		}))
	})

	It("lists a scene resumed by another campaign as activated, also in the same scene", func(ctx SpecContext) {
		asGM := as(ctx, gm)
		other := &models.Campaign{Name: "Company"}
		Expect(camps.CreateWithUser(asGM, other, gm)).To(Succeed())
		_, err := scene.SwitchCampaign(asGM, other.ID)
		Expect(err).ToNot(HaveOccurred())
		_, err = scene.Activate(asGM, "cave", "")
		Expect(err).ToNot(HaveOccurred())
		_, err = scene.SwitchCampaign(asGM, campaign.ID)
		Expect(err).ToNot(HaveOccurred())
		_, err = scene.Activate(asGM, "cave", "night")
		Expect(err).ToNot(HaveOccurred())

		_, err = scene.SwitchCampaign(asGM, other.ID)
		Expect(err).ToNot(HaveOccurred())

		logged := entries(other.ID)
		Expect(logged[len(logged)-1]).To(Equal("Anna scene.activated cave"))
	})

	It("names who made each of the changes made at the same time", func(ctx SpecContext) {
		asGM := as(ctx, gm)
		_, err := scene.SwitchCampaign(asGM, campaign.ID)
		Expect(err).ToNot(HaveOccurred())
		_, err = scene.Activate(asGM, "cave", "")
		Expect(err).ToNot(HaveOccurred())

		var wg sync.WaitGroup
		for _, variant := range []string{"night", ""} {
			user := &models.User{ID: "user-" + variant, Username: "to " + variant}
			wg.Go(func() {
				defer GinkgoRecover()
				for range 10 {
					_, err := scene.SetVariant(as(ctx, user), variant)
					Expect(err).ToNot(HaveOccurred())
				}
			})
		}
		wg.Wait()

		changes := entries(campaign.ID)[4:]
		Expect(changes).ToNot(BeEmpty())
		for _, change := range changes {
			Expect(change).To(BeElementOf("to night scene.variant_changed cave/night", "to  scene.variant_changed cave"))
		}
	})
})
