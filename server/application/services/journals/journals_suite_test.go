package journals_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestJournals(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Journals Suite")
}
