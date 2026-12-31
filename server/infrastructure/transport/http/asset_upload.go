package http

import (
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/application/services/characters"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/resources"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	assetsv1 "github.com/DaanV2/mechanus/server/proto/assets/v1"
	"google.golang.org/protobuf/encoding/protojson"
)

const (
	// AssetUploadRoute is the URL path assets are uploaded to.
	AssetUploadRoute = "/api/assets/upload"
	// AssetUploadSceneQuery is the query parameter with the scene to upload to, empty for the shared folder.
	AssetUploadSceneQuery = "scene_id"
	// AssetUploadPackQuery is the query parameter with the content pack to upload to the shared folder of.
	AssetUploadPackQuery = "pack"
	// AssetUploadPathQuery is the query parameter with the path of the new asset.
	AssetUploadPathQuery = "path"

	assetUploadLogger logging.Prefixed = "http-assets"
)

var _ http.Handler = &AssetUploadHandler{}

// CharacterImages decides who may add images to a character, and where they go, see [characters.Access].
type CharacterImages interface {
	// NewImagePath returns the path of the image in the shared folder.
	NewImagePath(ctx context.Context, caller campaigns.Caller, characterID, name string) (string, error)
}

// AssetSaver stores uploaded assets, see [assets.Manager.Save].
type AssetSaver interface {
	Save(ctx context.Context, sceneID, path string, content io.Reader) (*assets.Asset, error)
	MaxUploadSize() int64
}

// AssetUploadCharacterQuery is the query parameter with the character to upload an image of, path is then the
// name of the file.
const AssetUploadCharacterQuery = "character_id"

// AssetUploadHandler receives asset uploads: a POST with the file as its body, which unlike an RPC message is
// streamed to disk. Only users can upload, authenticated with the Authorization header: GMs to scenes and shared
// folders, players to their own characters.
type AssetUploadHandler struct {
	identities *authentication.IdentityResolver
	assets     AssetSaver
	characters CharacterImages
}

// NewAssetUploadHandler creates a new AssetUploadHandler.
func NewAssetUploadHandler(identities *authentication.IdentityResolver, saver AssetSaver, images CharacterImages) *AssetUploadHandler {
	return &AssetUploadHandler{identities: identities, assets: saver, characters: images}
}

// ServeHTTP implements http.Handler.
func (h *AssetUploadHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "upload assets with POST", http.StatusMethodNotAllowed)

		return
	}

	// Cookies are left out: a browser adds them to requests other sites make, which could then upload files
	headers := r.Header.Clone()
	headers.Del("Cookie")

	identity, err := h.identities.Resolve(r.Context(), headers)
	if err != nil {
		assetUploadLogger.From(r.Context()).Info("rejected credential", "error", err)
		http.Error(w, authentication.ErrInvalidCredential.Error(), http.StatusUnauthorized)

		return
	}
	query := r.URL.Query()
	characterID := query.Get(AssetUploadCharacterQuery)
	role := roles.GM
	if characterID != "" {
		role = roles.User // Which character is checked below
	}
	if err := authentication.PolicyRole(role).Authorize(identity); err != nil {
		status := http.StatusForbidden
		if errors.Is(err, authentication.ErrIdentityRequired) {
			status = http.StatusUnauthorized
		}
		http.Error(w, err.Error(), status)

		return
	}

	if characterID == "" {
		h.upload(w, r, identity, query.Get(AssetUploadSceneQuery), query.Get(AssetUploadPackQuery), query.Get(AssetUploadPathQuery))

		return
	}

	jwt := authentication.JWTContext{Valid: true, Claims: identity.Claims}
	caller := campaigns.Caller{UserID: identity.Claims.User.ID, GM: jwt.IsAuthenicatedWithRole(roles.GM)}
	p, err := h.characters.NewImagePath(r.Context(), caller, characterID, query.Get(AssetUploadPathQuery))
	if err != nil {
		h.refuseCharacter(w, r, identity, characterID, err)

		return
	}
	h.upload(w, r, identity, "", "", p)
}

// refuseCharacter answers an upload for a character that isn't allowed.
func (h *AssetUploadHandler) refuseCharacter(w http.ResponseWriter, r *http.Request, identity *authentication.Identity, characterID string, err error) {
	logger := assetUploadLogger.From(r.Context(), "userId", identity.ID, "characterId", characterID)

	status, message := characterStatus(err), err.Error()
	if status == http.StatusInternalServerError {
		logger.Error("could not check the upload of a character image", "error", err)
		message = "could not save the file"
	} else {
		logger.Info("refused upload", "error", err)
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(r.Body, h.assets.MaxUploadSize()))
	http.Error(w, message, status)
}

// characterStatus is the HTTP status of an error of the check on a character image.
func characterStatus(err error) int {
	switch {
	case errors.Is(err, campaigns.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, characters.ErrNotOwner):
		return http.StatusForbidden
	case errors.Is(err, campaigns.ErrMissingID), errors.Is(err, characters.ErrInvalidImageName):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

// upload saves the body as a new asset, the caller has done the checks.
func (h *AssetUploadHandler) upload(w http.ResponseWriter, r *http.Request, identity *authentication.Identity, sceneID, pack, p string) {
	logger := assetUploadLogger.From(r.Context(), "userId", identity.ID, "sceneId", sceneID, "pack", pack, "path", p)

	var asset *assets.Asset
	location, err := assets.Location(pack, sceneID)
	if err == nil {
		asset, err = h.assets.Save(r.Context(), location, p, r.Body)
	}
	if err != nil {
		status := uploadStatus(err)
		message := err.Error()
		if status == http.StatusInternalServerError {
			logger.Error("could not save the uploaded asset", "error", err)
			message = "could not save the file" // The error can name paths on the server
		} else {
			logger.Info("refused upload", "error", err)
		}
		// Answering while the file is still being sent can reset the connection, and the browser never sees why
		_, _ = io.Copy(io.Discard, io.LimitReader(r.Body, h.assets.MaxUploadSize()))
		http.Error(w, message, status)

		return
	}
	logger.Info("uploaded asset", "size", asset.Size)

	body, err := protojson.Marshal(&assetsv1.UploadAssetResponse{Asset: asset.Proto()})
	if err != nil {
		logger.Error("could not encode the upload response", "error", err)
		http.Error(w, "the file was saved, but the response could not be written", http.StatusInternalServerError)

		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if _, err := w.Write(body); err != nil {
		logger.Debug("could not write the upload response", "error", err)
	}
}

func uploadStatus(err error) int {
	switch {
	case errors.Is(err, assets.ErrUnsupportedType):
		return http.StatusUnsupportedMediaType
	case errors.Is(err, assets.ErrInvalidAsset), errors.Is(err, resources.ErrInvalidID):
		return http.StatusBadRequest
	case errors.Is(err, scenes.ErrSceneNotFound), errors.Is(err, assets.ErrPackNotFound):
		return http.StatusNotFound
	case errors.Is(err, assets.ErrAssetExists):
		return http.StatusConflict
	case errors.Is(err, assets.ErrAssetTooLarge):
		return http.StatusRequestEntityTooLarge
	default:
		return http.StatusInternalServerError
	}
}
