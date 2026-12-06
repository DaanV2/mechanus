package cmd_config_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/DaanV2/mechanus/server/cmd"
	"github.com/DaanV2/mechanus/server/infrastructure/config"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"gopkg.in/yaml.v3"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// exampleConfig is the sample users start from, it must stay valid.
var exampleConfig = filepath.Join("..", "..", "..", "docs", "examples", "config.yaml")

func runSchema() []byte {
	out := new(bytes.Buffer)
	root := cmd.RootCommand()
	root.SetOut(out)
	root.SetArgs([]string{"config", "schema", "--id", "https://example.test/schema.json"})
	ExpectWithOffset(1, root.Execute()).To(Succeed())

	return out.Bytes()
}

func compile(data []byte) *jsonschema.Schema {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	ExpectWithOffset(1, err).ToNot(HaveOccurred())

	c := jsonschema.NewCompiler()
	ExpectWithOffset(1, c.AddResource("https://example.test/schema.json", doc)).To(Succeed())
	s, err := c.Compile("https://example.test/schema.json")
	ExpectWithOffset(1, err).ToNot(HaveOccurred())

	return s
}

// readExample reads the repo's example config, a fixed path.
func readExample() []byte {
	data, err := os.ReadFile(exampleConfig) //nolint:gosec // fixed path inside the repo
	ExpectWithOffset(1, err).ToNot(HaveOccurred())

	return data
}

func yamlAsJSON(data []byte) any {
	var v any
	ExpectWithOffset(1, yaml.Unmarshal(data, &v)).To(Succeed())
	j, err := json.Marshal(v)
	ExpectWithOffset(1, err).ToNot(HaveOccurred())
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(j))
	ExpectWithOffset(1, err).ToNot(HaveOccurred())

	return doc
}

var _ = Describe("config schema", func() {
	var data []byte

	BeforeEach(func() {
		data = runSchema()
	})

	It("prints a valid JSON Schema with the id", func() {
		var parsed map[string]any
		Expect(json.Unmarshal(data, &parsed)).To(Succeed())
		Expect(parsed["$schema"]).To(Equal(config.SchemaDialect))
		Expect(parsed["$id"]).To(Equal("https://example.test/schema.json"))
		Expect(compile(data)).ToNot(BeNil())
	})

	It("describes every setting of every config set", func() {
		for _, set := range config.AllConfigs() {
			for name, f := range set.All() {
				Expect(strings.TrimSpace(f.Description())).ToNot(BeEmpty(), "setting %q has no description", name)
			}
		}

		_, err := config.BuildSchema("", config.AllConfigs()...)
		Expect(err).ToNot(HaveOccurred())
	})

	It("accepts the example config", func() {
		example := readExample()

		Expect(compile(data).Validate(yamlAsJSON(example))).To(Succeed())
	})

	It("knows every key of the example config", func() {
		example := readExample()

		var parsed map[string]any
		Expect(yaml.Unmarshal(example, &parsed)).To(Succeed())

		var schema struct {
			Properties map[string]any `json:"properties"`
		}
		Expect(json.Unmarshal(data, &schema)).To(Succeed())

		var check func(path string, node map[string]any, props map[string]any)
		check = func(path string, node map[string]any, props map[string]any) {
			for k, v := range node {
				p, ok := props[path+k]
				if !ok {
					p, ok = props[k]
				}
				Expect(ok).To(BeTrue(), "the example config has the key %q, the schema doesn't", path+k)

				if child, isMap := v.(map[string]any); isMap {
					sub, _ := p.(map[string]any)["properties"].(map[string]any)
					check("", child, sub)
				}
			}
		}
		check("", parsed, schema.Properties)
	})

	It("rejects a value of the wrong type", func() {
		bad := yamlAsJSON([]byte("server:\n  port: not-a-number\n"))

		Expect(compile(data).Validate(bad)).ToNot(Succeed())
	})

	It("accepts a $schema key and unknown keys", func() {
		doc := yamlAsJSON([]byte("$schema: https://example.test/schema.json\nfrom-the-future:\n  setting: 1\n"))

		Expect(compile(data).Validate(doc)).To(Succeed())
	})
})
