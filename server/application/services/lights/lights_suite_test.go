package lights_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestLights(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Light Driver Suite")
}
