package config

import (
	"path/filepath"

	"github.com/DaanV2/mechanus/server/infrastructure/config/paths"
)

func ConfigPaths() []string {
	appConfStr, _ := paths.GetAppConfigDir()
	userStr, _ := paths.GetUserDataDir()

	return []string{
		".config",
		filepath.Join(appConfStr, ".config"),
		filepath.Join(userStr, ".config"),
		appConfStr,
		userStr,
	}
}
