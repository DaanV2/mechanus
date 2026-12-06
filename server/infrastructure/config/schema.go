package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// SchemaDialect is the JSON Schema dialect of the generated schema.
const SchemaDialect = "https://json-schema.org/draft/2020-12/schema"

// durationPattern matches what time.ParseDuration accepts, such as "1h30m" or "250ms".
const durationPattern = `^([0-9]+(\.[0-9]+)?(ns|us|µs|ms|s|m|h))+$`

var secretName = regexp.MustCompile(`(?i)(password|secret|token)`)

// SchemaProperty is one node of the generated schema: a setting, or an object grouping settings.
type SchemaProperty struct {
	Type        string                     `json:"type,omitempty"`
	Description string                     `json:"description,omitempty"`
	Default     any                        `json:"default,omitempty"`
	Pattern     string                     `json:"pattern,omitempty"`
	Items       *SchemaProperty            `json:"items,omitempty"`
	Properties  map[string]*SchemaProperty `json:"properties,omitempty"`
	// Flag is the command line flag, `--<flag>`.
	Flag string `json:"x-mechanus-flag,omitempty"`
	// Env is the environment variable that sets the value.
	Env string `json:"x-mechanus-env,omitempty"`
	// ConfigSet is the name of the config set the setting belongs to.
	ConfigSet string `json:"x-mechanus-config-set,omitempty"`
}

// Schema is the JSON Schema of the config file.
type Schema struct {
	Dialect     string                     `json:"$schema"`
	ID          string                     `json:"$id,omitempty"`
	Title       string                     `json:"title"`
	Description string                     `json:"description"`
	Type        string                     `json:"type"`
	Properties  map[string]*SchemaProperty `json:"properties"`
}

// BuildSchema describes every setting of the given config sets as a JSON Schema of the config file.
// Keys are nested on their dots: `server.static.folder` is `server` > `static` > `folder`.
// Unknown keys are allowed, so a config file written for another release still validates, and
// `$schema` is allowed so a config file can reference the published schema.
//
// Defaults of settings that look like secrets are left out, and so are defaults that are empty.
func BuildSchema(id string, sets ...*Config) (*Schema, error) {
	s := &Schema{
		Dialect:     SchemaDialect,
		ID:          id,
		Title:       "Mechanus config",
		Description: "The settings of config.yaml. Every setting can also be set with a command line flag or an environment variable, see x-mechanus-flag and x-mechanus-env.",
		Type:        "object",
		Properties: map[string]*SchemaProperty{
			"$schema": {Type: "string", Description: "The location of this schema, for editors."},
		},
	}

	var errs []error
	for _, set := range sets {
		for name, f := range set.All() {
			p, err := propertyOf(set, name, f)
			if err != nil {
				errs = append(errs, err)

				continue
			}

			if err := insertProperty(s.Properties, strings.Split(name, "."), p); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", name, err))
			}
		}
	}

	return s, errors.Join(errs...)
}

// MarshalSchema renders the schema as indented JSON, with the keys in a fixed order.
func MarshalSchema(s *Schema) ([]byte, error) {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshalling schema: %w", err)
	}

	return append(data, '\n'), nil
}

func insertProperty(into map[string]*SchemaProperty, path []string, p *SchemaProperty) error {
	head := path[0]
	if len(path) == 1 {
		if _, exists := into[head]; exists {
			return errors.New("is defined twice, or is also the parent of another setting")
		}
		into[head] = p

		return nil
	}

	node, ok := into[head]
	if !ok {
		node = &SchemaProperty{Type: "object", Properties: map[string]*SchemaProperty{}}
		into[head] = node
	}
	if node.Properties == nil {
		return fmt.Errorf("%q is a setting and also the parent of another setting", head)
	}

	return insertProperty(node.Properties, path[1:], p)
}

func propertyOf(set *Config, name string, f BaseFlag) (*SchemaProperty, error) {
	if strings.TrimSpace(f.Description()) == "" {
		return nil, fmt.Errorf("setting %q has no description", name)
	}

	p := &SchemaProperty{
		Description: f.Description(),
		Flag:        name,
		Env:         EnvName(name),
		ConfigSet:   set.name,
	}

	def := f.Default()
	switch f.Kind() {
	case "bool":
		p.Type = "boolean"
		if b, err := strconv.ParseBool(def); err == nil && b {
			p.Default = b
		}
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64":
		p.Type = "integer"
		if i, err := strconv.ParseInt(def, 10, 64); err == nil && i != 0 {
			p.Default = i
		}
	case "duration":
		p.Type = "string"
		p.Pattern = durationPattern
		if def != "" && def != "0s" {
			p.Default = def
		}
	case "stringArray", "stringSlice":
		p.Type = "array"
		p.Items = &SchemaProperty{Type: "string"}
		if items := parseList(def); len(items) > 0 {
			p.Default = items
		}
	case "string":
		p.Type = "string"
		// A default that looks like a secret is never published.
		if def != "" && !secretName.MatchString(name) {
			p.Default = def
		}
	default:
		return nil, fmt.Errorf("setting %q has the unsupported type %q", name, f.Kind())
	}

	return p, nil
}

// parseList parses the "[a,b]" form pflag prints for a list default.
func parseList(def string) []string {
	def = strings.Trim(def, "[]")
	if def == "" {
		return nil
	}

	items := strings.Split(def, ",")

	return items
}
