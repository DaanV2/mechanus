package logging_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"

	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/charmbracelet/log"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("HttpMiddleware", func() {
	It("should log the path of a request, never its query string", func(ctx SpecContext) {
		out := &bytes.Buffer{}
		level := log.GetLevel()
		log.SetOutput(out)
		log.SetLevel(log.DebugLevel)
		DeferCleanup(func() {
			log.SetOutput(os.Stderr)
			log.SetLevel(level)
		})
		handler := logging.HttpMiddleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			logging.From(r.Context()).Info("handled")
		}))

		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/users/signup?invite=secret-invite", nil)
		handler.ServeHTTP(httptest.NewRecorder(), req)

		Expect(out.String()).To(ContainSubstring("/users/signup"))
		Expect(out.String()).To(ContainSubstring("handled"))
		Expect(out.String()).ToNot(ContainSubstring("secret-invite"))
	})
})
