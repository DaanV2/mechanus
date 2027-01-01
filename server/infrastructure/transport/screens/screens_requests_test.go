package screens_test

import (
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens"
	screensv1 "github.com/DaanV2/mechanus/server/proto/screens/v1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("initial setup", func() {
	blank := func(overlays ...*screensv1.Overlay) *screensv1.ScreenState {
		return &screensv1.ScreenState{View: &screensv1.View{Kind: screensv1.ViewKind_VIEW_KIND_BLANK, Overlay: overlays}}
	}

	It("adds the splash screen to a blank view", func() {
		Expect(screens.InitialSetup(blank())).To(HaveLen(2))
	})

	It("keeps the splash screen off a blank view with overlays, which it would cover", func() {
		overlay := &screensv1.Overlay{Kind: screensv1.OverlayKind_OVERLAY_KIND_ENTITIES}

		Expect(screens.InitialSetup(blank(overlay))).To(HaveLen(1))
	})
})
