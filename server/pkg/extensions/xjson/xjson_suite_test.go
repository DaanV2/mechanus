package xjson_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestXjson(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Xjson Suite")
}
