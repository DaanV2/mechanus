// Package xyaml reads and writes YAML.
package xyaml

import (
	"bytes"

	"gopkg.in/yaml.v3"
)

// MarshalIndent returns v as YAML indented with two spaces, for files people read. It ends with a newline.
func MarshalIndent(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
