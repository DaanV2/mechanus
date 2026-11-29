// Package xjson reads and writes JSON.
package xjson

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/DaanV2/mechanus/server/pkg/extensions/xos"
)

// Decode reads the next JSON value from r into a new T. Whatever follows the value is not checked.
func Decode[T any](r io.Reader) (*T, error) {
	return decode[T](json.NewDecoder(r))
}

// DecodeStrict is [Decode], but refuses fields T doesn't have. Use it for files written by hand, where
// a typo would otherwise silently do nothing.
func DecodeStrict[T any](r io.Reader) (*T, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()

	return decode[T](dec)
}

func decode[T any](dec *json.Decoder) (*T, error) {
	result := new(T)
	if err := dec.Decode(result); err != nil {
		return nil, err
	}

	return result, nil
}

// ReadFile reads the file, which has to hold exactly one JSON value, into a new T. The caller is
// responsible for the path being one that may be read.
func ReadFile[T any](name string) (*T, error) {
	data, err := os.ReadFile(filepath.Clean(name))
	if err != nil {
		return nil, fmt.Errorf("reading file: %w", err)
	}
	result := new(T)
	if err := json.Unmarshal(data, result); err != nil {
		return nil, fmt.Errorf("decoding %q: %w", name, err)
	}

	return result, nil
}

// WriteFile writes v as JSON to the file, with the default file permissions. The folder has to exist.
func WriteFile(name string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("encoding %q: %w", name, err)
	}
	if err := xos.WriteFile(name, data); err != nil {
		return fmt.Errorf("writing file: %w", err)
	}

	return nil
}

// MarshalIndent returns v as JSON indented with two spaces, for files people read. It has no newline at
// the end.
func MarshalIndent(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}

// Convert decodes in, as JSON, into out, which has to be a pointer. This converts between types that share
// their JSON field names, such as a struct and a map[string]any. Errors are those of encoding/json, for the
// caller to add context to.
func Convert(in, out any) error {
	data, err := json.Marshal(in)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, out)
}
