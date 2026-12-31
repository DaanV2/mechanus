package config

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/viper"
)

// neverSaved are the settings that are not written to a config file.
var neverSaved []string

// NeverSave keeps a setting out of the config files that are written, such as a key. A value the file already
// holds stays. Call it from an init function.
func NeverSave(name string) {
	neverSaved = append(neverSaved, name)
}

// DefaultFile is the config file that is written when none was read.
func DefaultFile() string {
	return filepath.Join(ConfigPaths()[0], "config.yaml")
}

// Save writes the settings to the file, replacing it.
func Save(path string) error {
	out, err := toSave(path)
	if err != nil {
		return err
	}

	return out.WriteConfigAs(path)
}

// SaveNew writes the settings to the file, and returns [viper.ConfigFileAlreadyExistsError] if it exists.
func SaveNew(path string) error {
	out, err := toSave(path)
	if err != nil {
		return err
	}

	return out.SafeWriteConfigAs(path)
}

// toSave returns the settings as they are written to the file.
func toSave(path string) (*viper.Viper, error) {
	settings := viper.AllSettings()

	// What the file holds now, without the environment and flags
	file := viper.New()
	file.SetConfigFile(path)
	// A file that is missing or can't be read holds nothing to keep
	_ = file.ReadInConfig()

	for _, name := range neverSaved {
		parts := strings.Split(name, ".")
		section := settings
		for _, part := range parts[:len(parts)-1] {
			next, ok := section[part].(map[string]any)
			if !ok {
				next = map[string]any{}
				section[part] = next
			}
			section = next
		}

		last := parts[len(parts)-1]
		delete(section, last)
		if file.InConfig(name) && !slices.Contains([]any{nil, ""}, file.Get(name)) {
			section[last] = file.Get(name)
		}
	}

	out := viper.New()
	out.SetConfigType("yaml")
	if err := out.MergeConfigMap(settings); err != nil {
		return nil, fmt.Errorf("collecting the settings: %w", err)
	}

	return out, nil
}
