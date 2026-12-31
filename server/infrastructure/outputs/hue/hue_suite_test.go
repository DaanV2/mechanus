package hue_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestHue(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Hue Output Suite")
}
