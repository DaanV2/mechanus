package assets

import (
	assetsv1 "github.com/DaanV2/mechanus/server/proto/assets/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Proto returns the asset as the API describes it.
func (a *Asset) Proto() *assetsv1.Asset {
	return &assetsv1.Asset{
		SceneId:    a.SceneID,
		Pack:       a.Pack,
		Path:       a.Path,
		Reference:  a.Reference,
		Url:        a.URL,
		MediaType:  a.MediaType,
		Size:       a.Size,
		ModifiedAt: timestamppb.New(a.ModTime),
	}
}
