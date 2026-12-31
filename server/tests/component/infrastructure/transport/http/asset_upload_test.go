package http_test

import (
	"context"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	appcharacters "github.com/DaanV2/mechanus/server/application/services/characters"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/keyvalue"
	mhttp "github.com/DaanV2/mechanus/server/infrastructure/transport/http"
	assetsv1 "github.com/DaanV2/mechanus/server/proto/assets/v1"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
	"google.golang.org/protobuf/encoding/protojson"
)

var _ = Describe("AssetUploadHandler", func() {
	const maxSize = 64

	var (
		characters *fakeCharacters
		jwts       *authentication.JWTService
		handler    *mhttp.AssetUploadHandler
		dir        string
	)

	BeforeEach(func(setupCtx SpecContext) {
		db := util_test.CreateDatabase(setupCtx)
		keys, err := authentication.NewKeyManager(keyvalue.DBStorage[*authentication.KeyData](db))
		Expect(err).ShouldNot(HaveOccurred())
		jwts = authentication.NewJWTService(authentication.NewJTIService(db), keys)

		configStore, configDir := util_test.CreateConfigStore(setupCtx, nil, &scenes.Config{ID: "cave"})
		dir = configDir
		manager := assets.NewManager(dir, assets.NewStore(os.DirFS(dir)), configStore, maxSize)
		characters = &fakeCharacters{}
		handler = mhttp.NewAssetUploadHandler(authentication.NewIdentityResolver(jwts), manager, characters)
	})

	token := func(ctx context.Context, userRole roles.Role) string {
		GinkgoHelper()
		user := util_test.CreateGM()
		user.Roles = []string{userRole.String()}
		tokens, err := jwts.CreateSession(ctx, user, authentication.GrantPassword)
		Expect(err).ShouldNot(HaveOccurred())

		return tokens.Access
	}
	asGM := func(ctx context.Context) http.Header {
		return http.Header{"Authorization": {"Bearer " + token(ctx, roles.GM)}}
	}

	call := func(ctx context.Context, method string, headers http.Header, sceneID, p, body string) *httptest.ResponseRecorder {
		query := url.Values{mhttp.AssetUploadSceneQuery: {sceneID}, mhttp.AssetUploadPathQuery: {p}}
		req := httptest.NewRequestWithContext(ctx, method, mhttp.AssetUploadRoute+"?"+query.Encode(), strings.NewReader(body))
		req.Header = headers
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		return rec
	}
	upload := func(ctx context.Context, headers http.Header, sceneID, p, body string) *httptest.ResponseRecorder {
		return call(ctx, http.MethodPost, headers, sceneID, p, body)
	}

	It("uploads to the shared folder of a content pack", func(ctx SpecContext) {
		util_test.WriteRawFile(dir, "packs/goblins/scenes/keep", "")
		post := func(pack string) int {
			query := url.Values{mhttp.AssetUploadPackQuery: {pack}, mhttp.AssetUploadPathQuery: {"barrel.png"}}
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, mhttp.AssetUploadRoute+"?"+query.Encode(), strings.NewReader("barrel"))
			req.Header = asGM(ctx)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			return rec.Code
		}

		Expect(post("goblins")).To(Equal(http.StatusCreated))
		Expect(filepath.Join(dir, "packs", "goblins", "shared", "barrel.png")).To(BeAnExistingFile())
		Expect(filepath.Join(dir, "shared", "barrel.png")).ToNot(BeAnExistingFile())
		Expect(post("trolls")).To(Equal(http.StatusNotFound))
	})

	// files returns every file in the config folder
	files := func() []string {
		GinkgoHelper()
		var result []string
		Expect(fs.WalkDir(os.DirFS(dir), ".", func(p string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() {
				result = append(result, p)
			}

			return err
		})).To(Succeed())

		return result
	}

	It("saves the body as an asset of the scene", func(ctx SpecContext) {
		rec := upload(ctx, asGM(ctx), "cave", "maps/cave.webp", "a cave")
		Expect(rec.Code).To(Equal(http.StatusCreated), rec.Body.String())
		Expect(rec.Header().Get("Content-Type")).To(Equal("application/json"))

		resp := &assetsv1.UploadAssetResponse{}
		Expect(protojson.Unmarshal(rec.Body.Bytes(), resp)).To(Succeed())
		Expect(resp.GetAsset().GetReference()).To(Equal("maps/cave.webp"))
		Expect(resp.GetAsset().GetSceneId()).To(Equal("cave"))

		data, err := fs.ReadFile(os.DirFS(dir), "scenes/cave/maps/cave.webp")
		Expect(err).ToNot(HaveOccurred())
		Expect(string(data)).To(Equal("a cave"))
	})

	DescribeTable("refuses without writing anything",
		func(ctx SpecContext, sceneID, p, body string, status int) {
			Expect(upload(ctx, asGM(ctx), "", "taken.png", "taken").Code).To(Equal(http.StatusCreated))
			before := files()

			Expect(upload(ctx, asGM(ctx), sceneID, p, body).Code).To(Equal(status))
			Expect(files()).To(Equal(before))
		},
		Entry("path traversal", "", "../rooms/room.png", "x", http.StatusBadRequest),
		Entry("path traversal with backslashes", "cave", `..\..\rooms\room.png`, "x", http.StatusBadRequest),
		Entry("path traversal in the scene id", "../rooms", "room.png", "x", http.StatusBadRequest),
		Entry("absolute path", "", "/etc/logo.png", "x", http.StatusBadRequest),
		Entry("scene config", "", "../scenes/cave.yaml", "x", http.StatusBadRequest),
		Entry("unsupported type", "", "page.html", "x", http.StatusUnsupportedMediaType),
		Entry("unknown scene", "castle", "map.png", "x", http.StatusNotFound),
		Entry("name in use", "", "taken.png", "x", http.StatusConflict),
		Entry("too large", "", "big.png", strings.Repeat("x", maxSize+1), http.StatusRequestEntityTooLarge),
		Entry("empty", "", "empty.png", "", http.StatusBadRequest),
	)

	DescribeTable("only lets users upload",
		func(ctx SpecContext, headers func(context.Context) http.Header, status int) {
			before := files()

			Expect(upload(ctx, headers(ctx), "", "logo.png", "logo").Code).To(Equal(status))
			Expect(files()).To(Equal(before))
		},
		Entry("no credential", func(context.Context) http.Header { return http.Header{} }, http.StatusUnauthorized),
		Entry("invalid token", func(context.Context) http.Header {
			return http.Header{"Authorization": {"Bearer not.a.jwt"}}
		}, http.StatusUnauthorized),
		Entry("a viewer", func(ctx context.Context) http.Header {
			return http.Header{"Authorization": {"Bearer " + token(ctx, roles.Viewer)}}
		}, http.StatusForbidden),
		Entry("a user without the gm role", func(ctx context.Context) http.Header {
			return http.Header{"Authorization": {"Bearer " + token(ctx, roles.User)}}
		}, http.StatusForbidden),
		Entry("a paired device", func(ctx context.Context) http.Header {
			tokens, err := jwts.CreateDeviceSession(ctx, "tv-1", "Table TV")
			Expect(err).ShouldNot(HaveOccurred())

			return http.Header{"Authorization": {"Device " + tokens.Access}}
		}, http.StatusForbidden),
		// A browser sends cookies along with requests that other sites make
		Entry("only a cookie", func(ctx context.Context) http.Header {
			cookie := authentication.AccessTokenCookie + "=" + url.PathEscape("Bearer "+token(ctx, roles.User))

			return http.Header{"Cookie": {cookie}}
		}, http.StatusUnauthorized),
	)

	Describe("an image of a character", func() {
		post := func(ctx context.Context, headers http.Header) int {
			query := url.Values{mhttp.AssetUploadCharacterQuery: {"robin"}, mhttp.AssetUploadPathQuery: {"token.png"}}
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, mhttp.AssetUploadRoute+"?"+query.Encode(), strings.NewReader("token"))
			req.Header = headers
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			return rec.Code
		}
		asPlayer := func(ctx context.Context) http.Header {
			return http.Header{"Authorization": {"Bearer " + token(ctx, roles.User)}}
		}

		It("goes where the character's images are, also for a player", func(ctx SpecContext) {
			Expect(post(ctx, asPlayer(ctx))).To(Equal(http.StatusCreated))
			Expect(filepath.Join(dir, "shared", "characters", "robin", "token.png")).To(BeAnExistingFile())
		})

		It("is refused when the character may not be changed", func(ctx SpecContext) {
			characters.err = appcharacters.ErrNotOwner
			before := files()

			Expect(post(ctx, asPlayer(ctx))).To(Equal(http.StatusForbidden))
			Expect(files()).To(Equal(before))
		})

		DescribeTable("answers why the check refused",
			func(ctx SpecContext, err error, status int) {
				characters.err = err

				Expect(post(ctx, asPlayer(ctx))).To(Equal(status))
			},
			Entry("unknown character", campaigns.ErrNotFound, http.StatusNotFound),
			Entry("missing id", campaigns.ErrMissingID, http.StatusBadRequest),
			Entry("not an image name", appcharacters.ErrInvalidImageName, http.StatusBadRequest),
			Entry("a failure of the server", io.ErrUnexpectedEOF, http.StatusInternalServerError),
		)

		It("is refused without a user", func(ctx SpecContext) {
			Expect(post(ctx, http.Header{})).To(Equal(http.StatusUnauthorized))
		})
	})

	It("only accepts POST", func(ctx SpecContext) {
		rec := call(ctx, http.MethodGet, asGM(ctx), "", "logo.png", "")
		Expect(rec.Code).To(Equal(http.StatusMethodNotAllowed))
		Expect(rec.Header().Get("Allow")).To(Equal(http.MethodPost))
	})
})

// fakeCharacters stands in for the check of who may add an image to a character.
type fakeCharacters struct{ err error }

func (f *fakeCharacters) NewImagePath(_ context.Context, _ campaigns.Caller, characterID, name string) (string, error) {
	return "characters/" + characterID + "/" + name, f.err
}
