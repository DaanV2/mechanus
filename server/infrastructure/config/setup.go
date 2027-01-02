package config

import (
	"errors"

	"github.com/DaanV2/mechanus/server/infrastructure/config/paths"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xio"
	"github.com/charmbracelet/log"
	"github.com/spf13/viper"
)

// Config loads the necassary files, and values.
func SetupConfig() {
	viper.AutomaticEnv()
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := errors.AsType[viper.ConfigFileNotFoundError](err); ok {
			log.Debug("couldn't find a log file, falling back to defaults, arguments and environment files", "error", err)
			// Config file not found; ignore error if desired

			return
		}

		log.Fatal("error during reading config file", "error", err)
	}
}

func SetupViper() {
	viper.SetEnvKeyReplacer(EnvironmentNamer())
	viper.SetConfigType("yaml")

	cfgs := ConfigPaths()
	xio.MakeDirAll(cfgs[0])

	for _, v := range cfgs {
		viper.AddConfigPath(v)
	}
}

// SetupFolders makes sure the folders of the app exist, looking one up creates it.
func SetupFolders() {
	_, _ = paths.GetAppConfigDir()
	_, _ = paths.GetStateDir()
	_, _ = paths.GetUserDataDir()
}
