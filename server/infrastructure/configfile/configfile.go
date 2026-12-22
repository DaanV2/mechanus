package configfile

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/DaanV2/mechanus/server/pkg/extensions/xjson"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xyaml"
	"gopkg.in/yaml.v3"
)

// VersionField is the name of the field every config file carries its format version in.
const VersionField = "version"

var (
	// ErrUnsupportedFormat is returned for a file extension that is not a config file format.
	ErrUnsupportedFormat = errors.New("unsupported config file format")
	// ErrMissingVersion is returned for a file without a valid `version` field.
	ErrMissingVersion = errors.New("missing or invalid version")
	// ErrUnsupportedVersion is returned for a file with a version newer than this server supports.
	ErrUnsupportedVersion = errors.New("unsupported version")
)

// extensions are the supported file extensions, lower case.
var extensions = []string{".yaml", ".yml", ".json"}

// Extensions returns the supported file extensions.
func Extensions() []string {
	return slices.Clone(extensions)
}

// IsConfigFile reports whether the file name has a supported config file extension.
func IsConfigFile(name string) bool {
	return slices.Contains(extensions, strings.ToLower(filepath.Ext(name)))
}

// ID returns the file name without its extension: the ID of the scene or room the file defines.
func ID(name string) string {
	base := filepath.Base(name)

	return strings.TrimSuffix(base, filepath.Ext(base))
}

// Migration upgrades a decoded document from one version to the next. It may modify doc in place.
type Migration func(doc map[string]any) error

// Migrations is the ordered chain of migrations of one kind of config file. Versions start at 1:
// Migrations[0] upgrades version 1 to 2, Migrations[1] version 2 to 3, and so on. The current version
// is therefore len(Migrations)+1.
type Migrations []Migration

// Current returns the current (newest) version.
func (m Migrations) Current() int {
	return len(m) + 1
}

// Decode parses data as the format of the file name's extension, migrates it to the current version
// and decodes the result into out using its JSON field names, so YAML and JSON files share one schema.
func Decode(name string, data []byte, migrations Migrations, out any) error {
	doc, err := parse(name, data)
	if err != nil {
		return err
	}

	version, err := versionOf(doc)
	if err != nil {
		return err
	}
	if version > migrations.Current() {
		return fmt.Errorf("%w: %d, this server supports up to %d", ErrUnsupportedVersion, version, migrations.Current())
	}
	for v := version; v < migrations.Current(); v++ {
		if err := migrations[v-1](doc); err != nil {
			return fmt.Errorf("migrating from version %d to %d: %w", v, v+1, err)
		}
	}
	delete(doc, VersionField)

	if err := xjson.Convert(doc, out); err != nil {
		return fmt.Errorf("decoding: %w", err)
	}

	return nil
}

// Encode returns v as a file of the format of the file name's extension, with the given version. The version comes
// first, then the fields in the order v encodes them; numbers are written as JSON writes them.
func Encode(name string, version int, v any) ([]byte, error) {
	if !IsConfigFile(name) {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedFormat, filepath.Ext(name))
	}

	data, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("encoding %T: %w", v, err)
	}
	body, ok := bytes.CutPrefix(data, []byte("{"))
	if !ok {
		return nil, fmt.Errorf("%T is not an object", v)
	}

	// Put the version in front of the other fields
	doc := fmt.Appendf(nil, "{%q:%d", VersionField, version)
	if !bytes.Equal(body, []byte("}")) {
		doc = append(doc, ',')
	}
	doc = append(doc, body...)

	if strings.EqualFold(filepath.Ext(name), ".json") {
		var out bytes.Buffer
		if err := json.Indent(&out, doc, "", "  "); err != nil {
			return nil, err
		}
		out.WriteByte('\n')

		return out.Bytes(), nil
	}

	// Built from the JSON itself, which keeps the order and the numbers. Reading the JSON as YAML would not do, they
	// differ in what escapes and repeated keys mean
	dec := json.NewDecoder(bytes.NewReader(doc))
	dec.UseNumber()
	node, err := yamlNode(dec)
	if err != nil {
		return nil, fmt.Errorf("converting to YAML: %w", err)
	}

	return xyaml.MarshalIndent(node)
}

// yamlNode reads the next JSON value as a YAML node, written in block style with strings quoted where needed. Of a
// key used twice the last value is kept, as JSON decoding does.
func yamlNode(dec *json.Decoder) (*yaml.Node, error) {
	token, err := dec.Token()
	if err != nil {
		return nil, err
	}
	scalar := func(tag, value string) (*yaml.Node, error) {
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: tag, Value: value}, nil
	}

	switch v := token.(type) {
	case nil:
		return scalar("!!null", "null")
	case bool:
		return scalar("!!bool", strconv.FormatBool(v))
	case json.Number:
		if strings.ContainsAny(v.String(), ".eE") {
			return scalar("!!float", v.String())
		}

		return scalar("!!int", v.String())
	case string:
		node := &yaml.Node{}
		node.SetString(v)
		if v == "<<" {
			node.Style = yaml.DoubleQuotedStyle // Otherwise it merges maps
		}

		return node, nil
	case json.Delim:
		return yamlCollection(dec, v)
	default:
		return nil, fmt.Errorf("unexpected JSON token %v", token)
	}
}

// yamlCollection reads the rest of the JSON object or array that open started.
func yamlCollection(dec *json.Decoder, open json.Delim) (*yaml.Node, error) {
	node := &yaml.Node{Kind: yaml.SequenceNode}
	if open == '{' {
		node.Kind = yaml.MappingNode
	}

	keys := map[string]int{} // Key -> index of its value in Content
	for dec.More() {
		var key *yaml.Node
		if node.Kind == yaml.MappingNode {
			var err error
			if key, err = yamlNode(dec); err != nil {
				return nil, err
			}
		}
		value, err := yamlNode(dec)
		if err != nil {
			return nil, err
		}
		if key == nil {
			node.Content = append(node.Content, value)

			continue
		}
		if i, seen := keys[key.Value]; seen {
			node.Content[i] = value

			continue
		}
		keys[key.Value] = len(node.Content) + 1
		node.Content = append(node.Content, key, value)
	}
	_, err := dec.Token() // The closing delimiter

	return node, err
}

func parse(name string, data []byte) (map[string]any, error) {
	var doc map[string]any
	switch strings.ToLower(filepath.Ext(name)) {
	case ".json":
		if err := json.Unmarshal(data, &doc); err != nil {
			return nil, fmt.Errorf("parsing JSON: %w", err)
		}
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, &doc); err != nil {
			return nil, fmt.Errorf("parsing YAML: %w", err)
		}
	default:
		return nil, fmt.Errorf("%w: %q, use %s", ErrUnsupportedFormat, filepath.Ext(name), strings.Join(extensions, ", "))
	}
	if doc == nil {
		return nil, fmt.Errorf("%w: empty file", ErrMissingVersion)
	}

	return doc, nil
}

// versionOf reads the version field. JSON numbers decode as float64, YAML numbers as int.
func versionOf(doc map[string]any) (int, error) {
	raw, ok := doc[VersionField]
	if !ok {
		return 0, ErrMissingVersion
	}

	var version int
	switch v := raw.(type) {
	case int:
		version = v
	case float64:
		if v != math.Trunc(v) || v > math.MaxInt32 {
			return 0, fmt.Errorf("%w: %v", ErrMissingVersion, v)
		}
		version = int(v)
	default:
		return 0, fmt.Errorf("%w: %v", ErrMissingVersion, raw)
	}
	if version < 1 {
		return 0, fmt.Errorf("%w: %d", ErrMissingVersion, version)
	}

	return version, nil
}
