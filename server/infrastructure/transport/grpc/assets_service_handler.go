package grpc

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/resources"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/scenestore"
	assetsv1 "github.com/DaanV2/mechanus/server/proto/assets/v1"
	"github.com/DaanV2/mechanus/server/proto/assets/v1/assetsv1connect"
)

var _ assetsv1connect.AssetServiceHandler = &AssetServiceHandler{}

const (
	AssetLogger logging.Prefixed = "grpc-assets"
)

// errAssetFailure is what the caller is told about unexpected failures, which can name paths on the server.
var errAssetFailure = errors.New("could not access the asset files")

// AssetServiceHandler implements the assets gRPC service, the GM's management of scene and shared assets.
// Uploads go over plain HTTP, see the transport/http package.
type AssetServiceHandler struct {
	assets *assets.Manager
}

// NewAssetServiceHandler creates a new AssetServiceHandler.
func NewAssetServiceHandler(manager *assets.Manager) *AssetServiceHandler {
	return &AssetServiceHandler{assets: manager}
}

// List implements assetsv1connect.AssetServiceHandler.
func (a *AssetServiceHandler) List(ctx context.Context, req *connect.Request[assetsv1.ListAssetsRequest]) (*connect.Response[assetsv1.ListAssetsResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	location, err := assets.Location(req.Msg.GetPack(), req.Msg.GetSceneId())
	if err != nil {
		return nil, assetError(ctx, err)
	}

	return a.list(ctx, location)
}

// list returns the assets of the scene, or the shared ones. The caller has done the checks.
func (a *AssetServiceHandler) list(ctx context.Context, sceneID string) (*connect.Response[assetsv1.ListAssetsResponse], error) {
	list, err := a.assets.List(ctx, sceneID)
	if err != nil {
		return nil, assetError(ctx, err)
	}

	result := make([]*assetsv1.Asset, 0, len(list))
	for _, asset := range list {
		result = append(result, asset.Proto())
	}

	packs, err := a.assets.Packs()
	if err != nil {
		return nil, assetError(ctx, err)
	}

	maps, err := a.assets.BattleMaps(ctx, sceneID)
	if err != nil {
		return nil, assetError(ctx, err)
	}

	return connect.NewResponse(&assetsv1.ListAssetsResponse{
		Assets: result, MaxUploadSize: a.assets.MaxUploadSize(), Packs: packs, BattleMaps: maps,
	}), nil
}

// Rename implements assetsv1connect.AssetServiceHandler.
func (a *AssetServiceHandler) Rename(ctx context.Context, req *connect.Request[assetsv1.RenameAssetRequest]) (*connect.Response[assetsv1.RenameAssetResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	location, err := assets.Location(req.Msg.GetPack(), req.Msg.GetSceneId())
	if err != nil {
		return nil, assetError(ctx, err)
	}

	return a.rename(ctx, location, req.Msg.GetPath(), req.Msg.GetNewPath())
}

// rename moves the asset, the caller has done the checks.
func (a *AssetServiceHandler) rename(ctx context.Context, sceneID, from, to string) (*connect.Response[assetsv1.RenameAssetResponse], error) {
	asset, err := a.assets.Rename(ctx, sceneID, from, to)
	if err != nil {
		return nil, assetError(ctx, err)
	}
	AssetLogger.From(ctx).Info("renamed asset", append(assetLogFields(sceneID), "from", from, "to", to)...)

	return connect.NewResponse(&assetsv1.RenameAssetResponse{Asset: asset.Proto()}), nil
}

// Delete implements assetsv1connect.AssetServiceHandler.
func (a *AssetServiceHandler) Delete(ctx context.Context, req *connect.Request[assetsv1.DeleteAssetRequest]) (*connect.Response[assetsv1.DeleteAssetResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	location, err := assets.Location(req.Msg.GetPack(), req.Msg.GetSceneId())
	if err != nil {
		return nil, assetError(ctx, err)
	}

	return a.delete(ctx, location, req.Msg.GetPath())
}

// delete removes the asset, the caller has done the checks.
func (a *AssetServiceHandler) delete(ctx context.Context, sceneID, p string) (*connect.Response[assetsv1.DeleteAssetResponse], error) {
	if err := a.assets.Delete(ctx, sceneID, p); err != nil {
		return nil, assetError(ctx, err)
	}
	AssetLogger.From(ctx).Info("deleted asset", append(assetLogFields(sceneID), "path", p)...)

	return connect.NewResponse(&assetsv1.DeleteAssetResponse{}), nil
}

// assetLogFields names a location as the upload logs do: the scene and the pack it is in.
func assetLogFields(location string) []any {
	pack, scene := resources.SplitID(location)
	if scene == "" {
		location = ""
	}

	return []any{"sceneId", location, "pack", pack}
}

func assetError(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, assets.ErrInvalidAsset), errors.Is(err, assets.ErrUnsupportedType), errors.Is(err, scenestore.ErrInvalidID):
		return connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, assets.ErrAssetNotFound), errors.Is(err, scenes.ErrSceneNotFound), errors.Is(err, assets.ErrPackNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, assets.ErrAssetExists):
		return connect.NewError(connect.CodeAlreadyExists, err)
	default:
		AssetLogger.From(ctx).Error("asset operation failed", "error", err)

		return connect.NewError(connect.CodeInternal, errAssetFailure)
	}
}
