package assets

import "github.com/DaanV2/mechanus/server/infrastructure/config"

var (
	// ConfigSet is the configuration set of the asset management.
	ConfigSet         = config.New("assets")
	MaxUploadSizeFlag = ConfigSet.Int("assets.max-upload-size-mb", 512, "The largest asset file that can be uploaded, in MiB")
)

// MaxUploadSize returns the configured size limit of an uploaded asset, in bytes.
func MaxUploadSize() int64 {
	return int64(MaxUploadSizeFlag.Value()) << 20
}
