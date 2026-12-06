package config_test

import (
	"encoding/json"
	"time"

	"github.com/DaanV2/mechanus/server/infrastructure/config"
	"github.com/spf13/viper"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("BuildSchema", func() {
	It("nests keys on their dots and describes the types", func() {
		set := config.New("schematest-types")
		set.String("schematest.types.name", "web", "a name")
		set.Bool("schematest.types.on", true, "a switch")
		set.Int("schematest.types.count", 3, "a count")
		set.Duration("schematest.types.wait", 2*time.Second, "a wait")
		set.StringArray("schematest.types.list", []string{"a", "b"}, "a list")

		s, err := config.BuildSchema("https://example.test/s.json", set)
		Expect(err).ToNot(HaveOccurred())

		types := s.Properties["schematest"].Properties["types"].Properties
		Expect(types["name"].Type).To(Equal("string"))
		Expect(types["name"].Default).To(Equal("web"))
		Expect(types["name"].Flag).To(Equal("schematest.types.name"))
		Expect(types["name"].Env).To(Equal("SCHEMATEST_TYPES_NAME"))
		Expect(types["on"].Type).To(Equal("boolean"))
		Expect(types["on"].Default).To(BeTrue())
		Expect(types["count"].Type).To(Equal("integer"))
		Expect(types["count"].Default).To(Equal(int64(3)))
		Expect(types["wait"].Type).To(Equal("string"))
		Expect(types["wait"].Default).To(Equal("2s"))
		Expect(types["list"].Type).To(Equal("array"))
		Expect(types["list"].Default).To(Equal([]string{"a", "b"}))
		Expect(s.Properties).To(HaveKey("$schema"))
	})

	It("leaves out empty defaults and defaults that look like secrets", func() {
		set := config.New("schematest-secrets")
		set.String("schematest.secrets.empty", "", "an empty default")
		set.String("schematest.secrets.password", "hunter2", "a secret")
		set.Duration("schematest.secrets.token-duration", time.Hour, "not a secret, a duration")

		s, err := config.BuildSchema("", set)
		Expect(err).ToNot(HaveOccurred())

		props := s.Properties["schematest"].Properties["secrets"].Properties
		Expect(props["empty"].Default).To(BeNil())
		Expect(props["password"].Default).To(BeNil())
		Expect(props["token-duration"].Default).To(Equal("1h0m0s"))

		data, err := config.MarshalSchema(s)
		Expect(err).ToNot(HaveOccurred())
		Expect(string(data)).ToNot(ContainSubstring("hunter2"))
	})

	It("fails on a setting without a description", func() {
		set := config.New("schematest-undescribed")
		set.String("schematest.undescribed.name", "", " ")

		_, err := config.BuildSchema("", set)
		Expect(err).To(MatchError(ContainSubstring("schematest.undescribed.name")))
	})

	It("fails when a setting is also the parent of another", func() {
		set := config.New("schematest-conflict")
		set.String("schematest.conflict", "", "a setting")
		set.String("schematest.conflict.child", "", "a child")

		_, err := config.BuildSchema("", set)
		Expect(err).To(HaveOccurred())
	})

	It("renders deterministic JSON", func() {
		set := config.New("schematest-stable")
		set.String("schematest.stable.b", "", "b")
		set.String("schematest.stable.a", "", "a")

		first, err := config.BuildSchema("", set)
		Expect(err).ToNot(HaveOccurred())
		second, err := config.BuildSchema("", set)
		Expect(err).ToNot(HaveOccurred())

		a, _ := config.MarshalSchema(first)
		b, _ := config.MarshalSchema(second)
		Expect(a).To(Equal(b))
		Expect(json.Valid(a)).To(BeTrue())
	})
})

var _ = Describe("config file with a $schema key", func() {
	It("loads", func() {
		v := viper.New()
		v.SetConfigType("yaml")

		err := v.ReadConfig(stringsReader("$schema: https://example.test/schema.json\nserver:\n  port: 1\n"))
		Expect(err).ToNot(HaveOccurred())
		Expect(v.GetInt("server.port")).To(Equal(1))
	})
})
