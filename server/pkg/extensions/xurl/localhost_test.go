package xurl_test

import (
	xurl "github.com/DaanV2/mechanus/server/pkg/extensions/xurl"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("IsLocalHostOrigin", func() {
	DescribeTable("returns expected result",
		func(origin string, expected bool) {
			Expect(xurl.IsLocalHostOrigin(origin)).To(Equal(expected))
		},
		Entry("http://localhost", "http://localhost", true),
		Entry("http://127.0.0.1", "http://127.0.0.1", true),
		Entry("https://localhost", "https://localhost", true),
		Entry("https://127.0.0.1", "https://127.0.0.1", true),
		Entry("http://example.com", "http://example.com", false),
		Entry("https://192.168.1.1", "https://192.168.1.1", false),
		Entry("empty string", "", false),
		Entry("localhost with a port", "http://localhost:5173", true),
		Entry("loopback address with a port", "https://127.0.0.1:8443", true),
		Entry("host starting with localhost", "http://localhost.example.com", false),
		Entry("host starting with localhost and a dash", "https://localhost-example.com", false),
		Entry("host starting with the loopback address", "http://127.0.0.1.example.com", false),
		Entry("longer loopback address", "http://127.0.0.10", false),
		Entry("localhost as userinfo", "http://localhost@example.com", false),
		Entry("localhost with a port as userinfo", "http://localhost:80@example.com", false),
		Entry("userinfo before localhost", "http://user@localhost", false),
		Entry("path", "http://localhost/path", false),
		Entry("query", "http://localhost?query", false),
		Entry("port that isn't a number", "http://localhost:abc", false),
		Entry("other scheme", "ftp://localhost", false),
		Entry("no scheme", "localhost:5173", false),
		Entry("null", "null", false),
	)
})
