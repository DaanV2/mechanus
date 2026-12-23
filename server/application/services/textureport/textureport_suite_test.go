package textureport_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestTextureport(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Textureport Suite")
}
