// Package xformat converts between bytes and Go types in the format the type chooses, JSON when it doesn't. Use
// the package of a format, such as xjson, when the format is fixed.
package xformat

import (
	"encoding"
	"encoding/json"
	"reflect"
)

// Unmarshal tries to check if result matches any of the following marshallers, and if that fails, unmarshals via json
// [encoding.TextUnmarshaler] -> [encoding.BinaryUnmarshaler] -> [json.Unmarshal]
func Unmarshal(data []byte, result any) error {
	if v, ok := result.(encoding.TextUnmarshaler); ok {
		return v.UnmarshalText(data)
	}

	if v, ok := result.(encoding.BinaryUnmarshaler); ok {
		return v.UnmarshalBinary(data)
	}

	return json.Unmarshal(data, result)
}

// UnmarshalAs is [Unmarshal] into a new T. T may be a pointer type, in which case what it points to is
// allocated.
func UnmarshalAs[T any](data []byte) (T, error) {
	var result, empty T
	var target any = &result
	if t := reflect.TypeFor[T](); t.Kind() == reflect.Pointer {
		reflect.ValueOf(&result).Elem().Set(reflect.New(t.Elem()))
		target = result
	}

	if err := Unmarshal(data, target); err != nil {
		return empty, err
	}

	return result, nil
}

// Marshal tries to marshal the item using the following marshallers in order:
// [encoding.TextMarshaler] -> [encoding.BinaryMarshaler] -> [json.Marshal]
func Marshal(item any) ([]byte, error) {
	if v, ok := item.(encoding.TextMarshaler); ok {
		return v.MarshalText()
	}

	if v, ok := item.(encoding.BinaryMarshaler); ok {
		return v.MarshalBinary()
	}

	return json.Marshal(item)
}
