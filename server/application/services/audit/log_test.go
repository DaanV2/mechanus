package audit_test

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/application/services/audit"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type memoryWriter struct {
	lines map[string][]string
	err   error
}

func (w *memoryWriter) Append(campaignID string, _ time.Time, line []byte) error {
	if w.err != nil {
		return w.err
	}
	w.lines[campaignID] = append(w.lines[campaignID], string(line))

	return nil
}

func (w *memoryWriter) entries(campaignID string) []audit.Entry {
	GinkgoHelper()
	result := make([]audit.Entry, 0, len(w.lines[campaignID]))
	for _, line := range w.lines[campaignID] {
		var entry audit.Entry
		Expect(json.Unmarshal([]byte(line), &entry)).To(Succeed())
		Expect(entry.Time).ToNot(BeZero())
		entry.Time = time.Time{}
		result = append(result, entry)
	}

	return result
}

func as(ctx context.Context, id, name string) context.Context {
	return authentication.ContextWithJWT(ctx, &authentication.JWTClaims{User: authentication.JWTUser{ID: id, Name: name}}, true)
}

var _ = Describe("Log", func() {
	var (
		writer *memoryWriter
		log    *audit.Log
		gm     = &audit.Actor{ID: "u1", Name: "Anna"}
	)

	BeforeEach(func() {
		writer = &memoryWriter{lines: map[string][]string{}}
		log = audit.NewLog(writer)
	})

	It("records who changed the scene and the variant", func(ctx SpecContext) {
		cave := scenes.Ref{SceneID: "cave"}
		night := scenes.Ref{SceneID: "cave", VariantID: "night"}
		log.SceneChanged(as(ctx, "u1", "Anna"), &scenes.Transition{CampaignID: "c1", To: cave})
		log.SceneChanged(as(ctx, "u1", "Anna"), &scenes.Transition{CampaignID: "c1", From: cave, To: night})

		Expect(writer.entries("c1")).To(Equal([]audit.Entry{
			{Actor: gm, Action: "scene.activated", ID: "cave"},
			{Actor: gm, Action: "scene.variant_changed", ID: "cave", Variant: "night"},
		}))
	})

	It("records nothing for a scene nobody changed, such as one resumed after a restart", func(ctx SpecContext) {
		log.SceneChanged(ctx, &scenes.Transition{CampaignID: "c1", To: scenes.Ref{SceneID: "cave"}})

		Expect(writer.lines).To(BeEmpty())
	})

	It("records the campaign that stops and the one that starts being played", func(ctx SpecContext) {
		log.CampaignSwitched(as(ctx, "u1", "Anna"), appevents.IDSwitch{OldID: "c1", NewID: "c2"})

		Expect(writer.entries("c1")).To(Equal([]audit.Entry{{Actor: gm, Action: "campaign.play_stopped"}}))
		Expect(writer.entries("c2")).To(Equal([]audit.Entry{{Actor: gm, Action: "campaign.play_started"}}))
	})

	It("keeps a message with newlines in one line", func(ctx SpecContext) {
		text := "fog\n{\"action\":\"campaign.deleted\"}"
		log.MessageReceived(ctx, appevents.ExternalMessage{ID: "m1", Sender: "fog machine", CampaignID: "c1", Text: text})
		log.MessageReceived(ctx, appevents.ExternalMessage{ID: "m2", Sender: "fog machine", Text: "nothing is played"})

		Expect(writer.lines).To(HaveLen(1))
		Expect(writer.lines["c1"]).To(HaveLen(1))
		Expect(writer.lines["c1"][0]).ToNot(ContainSubstring("\n"))
		Expect(writer.entries("c1")).To(Equal([]audit.Entry{
			{Actor: &audit.Actor{Name: "fog machine"}, Action: "message.received", ID: "m1", Text: text},
		}))
	})

	It("names the new member as who did it when nobody is logged in yet", func(ctx SpecContext) {
		log.CampaignEdited(ctx, appevents.Edit{CampaignID: "c1", ID: "u2", Name: "Bo", Action: appevents.MemberAdded})

		Expect(writer.entries("c1")).To(Equal([]audit.Entry{
			{Actor: &audit.Actor{ID: "u2", Name: "Bo"}, Action: "campaign.member_added", ID: "u2", Name: "Bo"},
		}))
	})

	It("carries on when an entry can't be written", func(ctx SpecContext) {
		writer.err = errors.New("disk full")

		log.EntryEdited(as(ctx, "u1", "Anna"), appevents.Edit{CampaignID: "c1", ID: "e1", Action: appevents.Created})

		Expect(writer.lines).To(BeEmpty())
	})
})
