package xformat

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/DaanV2/mechanus/server/pkg/extensions/xos"
)

// The functions in this file always use JSON. Use [Marshal] and [Unmarshal] for types that choose their own
// format.

// DecodeJSON reads the next JSON value from r into a new T. Whatever follows the value is not checked.
func DecodeJSON[T any](r io.Reader) (*T, error) {
	return decodeJSON[T](json.NewDecoder(r))
}

// DecodeStrictJSON is [DecodeJSON], but refuses fields T doesn't have. Use it for files written by hand, where
// a typo would otherwise silently do nothing.
func DecodeStrictJSON[T any](r io.Reader) (*T, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()

	return decodeJSON[T](dec)
}

func decodeJSON[T any](dec *json.Decoder) (*T, error) {
	result := new(T)
	if err := dec.Decode(result); err != nil {
		return nil, err
	}

	return result, nil
}

// ReadJSONFile reads the file, which has to hold exactly one JSON value, into a new T. The caller is
// responsible for the path being one that may be read.
func ReadJSONFile[T any](name string) (*T, error) {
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

// WriteJSONFile writes v as JSON to the file, with the default file permissions. The folder has to exist.
func WriteJSONFile(name string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("encoding %q: %w", name, err)
	}
	if err := xos.WriteFile(name, data); err != nil {
		return fmt.Errorf("writing file: %w", err)
	}

	return nil
}

// MarshalIndentJSON returns v as JSON indented with two spaces, for files people read. It has no newline at
// the end.
func MarshalIndentJSON(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}

// ConvertJSON decodes in, as JSON, into out, which has to be a pointer. This converts between types that share
// their JSON field names, such as a struct and a map[string]any.
func ConvertJSON(in, out any) error {
	data, err := json.Marshal(in)
	if err != nil {
		return fmt.Errorf("encoding %T: %w", in, err)
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("decoding into %T: %w", out, err)
	}

	return nil
}
