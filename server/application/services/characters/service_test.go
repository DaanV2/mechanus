package characters_test

import (
	"slices"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/DaanV2/mechanus/server/application/services/characters"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
)

// images is a library with the images of these references.
type images []string

func (i images) HasImage(ref string) bool { return slices.Contains(i, ref) }

func (i images) IsImageName(string) bool { return true }

var _ = Describe("the art of a character", func() {
	const (
		own    = "shared:/characters/frodo/ring/token.png"
		other  = "shared:/druid.png"
		absent = "shared:/gone.png"
	)

	var (
		service   *characters.Service
		character *models.Character
	)

	BeforeEach(func() {
		service = characters.NewService(nil, nil, images{own, other})
		character = &models.Character{OwnerID: "frodo"}
		character.ID = "ring"
	})

	look := func(asset string) []scenes.Look {
		return []scenes.Look{{Name: "normal", Asset: asset}}
	}

	It("is one of its own images for a player, any shared one for a GM", func() {
		Expect(service.CheckLooks(character, look(own), false)).To(Succeed())
		Expect(service.CheckLooks(character, look(other), false)).To(MatchError(scenes.ErrInvalidTokenImage))
		Expect(service.CheckLooks(character, look(other), true)).To(Succeed())
		Expect(service.CheckLooks(character, look(absent), true)).To(MatchError(scenes.ErrInvalidTokenImage))
	})

	It("may stay what the character has already", func() {
		character.Looks = look(absent)

		Expect(service.CheckLooks(character, look(absent), false)).To(Succeed())
	})
})
