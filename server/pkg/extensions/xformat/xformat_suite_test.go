package xformat_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestXformat(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Xformat Suite")
}
