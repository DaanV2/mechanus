package initialization_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestInitialization(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Component: Initialization Suite")
}
