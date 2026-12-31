package screens_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	access "github.com/DaanV2/mechanus/server/engine/screens"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens/state"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	screensv1 "github.com/DaanV2/mechanus/server/proto/screens/v1"
)

// The fog tests reveal the area from the origin up to (4, 4), with a room nobody but the GM should learn about.
var (
	revealed = scenes.FogShape{Reveal: true, Points: []vectors.Vector2D{{}, {X: 4}, {X: 4, Y: 4}, {Y: 4}}}
	fogOn    = scenes.Fog{Enabled: true, Shapes: []scenes.FogShape{revealed}}
)

func fogState() *state.ScreenState {
	token := func(id string, x float64, aboveFog bool) *state.Entity {
		return &state.Entity{ID: id, Position: vectors.Vector2D{X: x, Y: 1}, Size: vectors.Vector2D{X: 1, Y: 1}, AboveFog: aboveFog}
	}
	st := battleMapState()
	st.Fog = &state.Fog{Fog: fogOn, Rooms: []scenes.MapRoom{{ID: "lair", Points: revealed.Points}}}
	st.Layers[1].Entities = map[string]*state.Entity{
		"hero":   token("hero", 8, true),
		"goblin": token("goblin", 8, false),
		"rat":    token("rat", 1, false),
	}

	return st
}

func tokenIDs(st *screensv1.ScreenState) []string {
	var ids []string
	for _, l := range st.GetLayer() {
		for _, e := range l.GetEntity() {
			ids = append(ids, e.GetId())
		}
	}

	return ids
}

var _ = Describe("Fog of war", func() {
	var (
		handler        *screens.ScreenHandler
		gm, player     *screenClient
		gmInfo, plInfo *access.ConnectionInfo
		manager        *screens.ScreenManager
		controller     *fakeController
	)

	BeforeEach(func(ctx SpecContext) {
		manager = screens.NewScreenManager()
		handler = manager.GetOrCreate("tv")
		handler.SetState(ctx, fogState())
		gmInfo = &access.ConnectionInfo{ID: "gm", Type: devices.DeviceTypeUser, Roles: []string{roles.GM.String()}}
		plInfo = &access.ConnectionInfo{ID: "player", Type: devices.DeviceTypeUser, Roles: []string{roles.User.String()}}
		controller = &fakeController{}
		gm = connectWith(ctx, controller, manager, "tv", gmInfo)
		player = connectScreen(ctx, manager, "tv", plInfo)
	})

	setup := &screensv1.ClientMessage{Action: &screensv1.ClientMessage_InitialSetupRequest{}}

	It("leaves fogged tokens and the rooms out of what a player gets", func(ctx SpecContext) {
		player.send(ctx, setup)
		st := player.read(ctx).GetInitialSetup().GetState()

		Expect(tokenIDs(st)).To(ConsistOf("hero", "rat"))
		Expect(st.GetFog().GetEnabled()).To(BeTrue())
		Expect(st.GetFog().GetShape()).To(HaveLen(1))
		Expect(st.GetFog().GetRoom()).To(BeEmpty())
		Expect(st.GetFog().GetEditable()).To(BeFalse())
	})

	It("sends a GM everything", func(ctx SpecContext) {
		gm.send(ctx, setup)
		st := gm.read(ctx).GetInitialSetup().GetState()

		Expect(tokenIDs(st)).To(ConsistOf("goblin", "hero", "rat"))
		Expect(st.GetFog().GetRoom()).To(HaveLen(1))
		Expect(st.GetFog().GetEditable()).To(BeTrue())
	})

	It("removes a token that moves into the fog, without telling where it went", func(ctx SpecContext) {
		Expect(handler.MoveEntity(ctx, "rat", vectors.Vector2D{X: 9, Y: 9})).To(BeTrue())

		Expect(gm.read(ctx).GetEntityUpdate().GetEntity().GetPosition().GetX()).To(Equal(9.0))
		Expect(player.read(ctx).GetEntityRemove().GetEntityId()).To(Equal("rat"))
	})

	It("says nothing to players about a token that moves within the fog", func(ctx SpecContext) {
		Expect(handler.MoveEntity(ctx, "goblin", vectors.Vector2D{X: 9, Y: 9})).To(BeTrue())
		Expect(handler.MoveEntity(ctx, "hero", vectors.Vector2D{X: 7, Y: 9})).To(BeTrue())

		Expect(player.read(ctx).GetEntityUpdate().GetEntity().GetId()).To(Equal("hero"), "the goblin's move was skipped")
	})

	It("adds and removes tokens for players when the fog changes", func(ctx SpecContext) {
		Expect(handler.SetFog(ctx, scenes.Fog{Enabled: true})).To(BeTrue())

		Expect(gm.read(ctx).GetFogUpdate().GetShape()).To(BeEmpty())
		data := player.readAll(ctx)
		Expect(data).To(HaveLen(2))
		Expect(data[0].GetFogUpdate().GetEnabled()).To(BeTrue())
		Expect(data[1].GetEntityRemove().GetEntityId()).To(Equal("rat"))

		Expect(handler.SetFog(ctx, scenes.Fog{})).To(BeTrue())

		data = player.readAll(ctx)
		Expect(data[0].GetFogUpdate().GetEnabled()).To(BeFalse())
		Expect([]string{data[1].GetEntityUpdate().GetEntity().GetId(), data[2].GetEntityUpdate().GetEntity().GetId()}).
			To(ConsistOf("goblin", "rat"))
		Expect(handler.State().GetFog()).To(BeNil())
	})

	It("ignores fog on a screen without a battle map", func(ctx SpecContext) {
		Expect(manager.GetOrCreate("wall").SetFog(ctx, fogOn)).To(BeFalse())
	})

	It("hands fog changes to the controller, and refuses an empty one", func(ctx SpecContext) {

		gm.send(ctx, &screensv1.ClientMessage{Action: &screensv1.ClientMessage_ChangeFog{ChangeFog: &screensv1.ChangeFog{}}})
		Expect(gm.read(ctx).GetActionError().GetCode()).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_INVALID_ARGUMENT))

		gm.send(ctx, &screensv1.ClientMessage{Action: &screensv1.ClientMessage_ChangeFog{ChangeFog: &screensv1.ChangeFog{
			Change: &screensv1.ChangeFog_Shape{Shape: &screensv1.FogShape{
				Reveal: true,
				Point:  []*screensv1.Vector2{{}, {X: 2}, {Y: 2}},
			}},
		}}})
		Eventually(func() []screens.FogChange {
			controller.lock.Lock()
			defer controller.lock.Unlock()

			return controller.fog
		}).Should(ConsistOf(screens.FogChange{
			Shape: &scenes.FogShape{Reveal: true, Points: []vectors.Vector2D{{}, {X: 2}, {Y: 2}}},
		}))
	})
})
