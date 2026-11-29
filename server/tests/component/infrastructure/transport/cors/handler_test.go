package cors_test

import (
	"net/http"
	"net/http/httptest"

	"github.com/DaanV2/mechanus/server/infrastructure/transport/cors"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("CORSHandler", func() {
	// request sends a request from origin through the handler and returns the response
	request := func(ctx SpecContext, cfg *cors.CORSConfig, origin string) *httptest.ResponseRecorder {
		handler := cors.NewCORSHandler(cfg, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}))

		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", nil)
		req.Header.Set("Origin", origin)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)

		return res
	}

	const allowed = "https://mechanus.example"

	for name, origins := range map[string][]string{
		"one allowed origin":      {allowed},
		"several allowed origins": {"http://table.example:8080", allowed},
	} {
		Context("with "+name, func() {
			cfg := &cors.CORSConfig{AllowedOrigins: origins}

			It("allows a listed origin", func(ctx SpecContext) {
				res := request(ctx, cfg, allowed)

				Expect(res.Code).To(Equal(http.StatusNoContent))
				Expect(res.Header().Get("Access-Control-Allow-Origin")).To(Equal(allowed))
			})

			DescribeTable("refuses an origin that only starts like a listed one",
				func(ctx SpecContext, origin string) {
					res := request(ctx, cfg, origin)

					Expect(res.Code).To(Equal(http.StatusForbidden))
					Expect(res.Header().Get("Access-Control-Allow-Origin")).ToNot(Equal(origin))
				},
				Entry("longer host", allowed+".other.test"),
				Entry("longer name", allowed+"-other.test"),
				Entry("another port", allowed+":8443"),
				Entry("userinfo", allowed+"@other.test"),
			)
		})
	}

	It("doesn't treat an empty entry as matching every origin", func(ctx SpecContext) {
		res := request(ctx, &cors.CORSConfig{AllowedOrigins: []string{allowed, ""}}, "https://other.test")

		Expect(res.Code).To(Equal(http.StatusForbidden))
	})

	Context("with localhost allowed", func() {
		cfg := &cors.CORSConfig{AllowedOrigins: []string{allowed}, AllowLocalHost: true}

		It("allows a local origin on any port", func(ctx SpecContext) {
			res := request(ctx, cfg, "http://localhost:5173")

			Expect(res.Code).To(Equal(http.StatusNoContent))
			Expect(res.Header().Get("Access-Control-Allow-Origin")).To(Equal("http://localhost:5173"))
		})

		It("refuses an origin that only starts like a local one", func(ctx SpecContext) {
			res := request(ctx, cfg, "http://localhost.other.test")

			Expect(res.Code).To(Equal(http.StatusForbidden))
		})
	})

	Context("with the default of every origin", func() {
		cfg := &cors.CORSConfig{AllowedOrigins: []string{"*"}, AllowLocalHost: true}

		It("echoes a local origin, so it may send credentials", func(ctx SpecContext) {
			res := request(ctx, cfg, "http://127.0.0.1:5173")

			Expect(res.Header().Get("Access-Control-Allow-Origin")).To(Equal("http://127.0.0.1:5173"))
		})

		DescribeTable("answers other origins with the wildcard, which browsers refuse credentials for",
			func(ctx SpecContext, origin string) {
				res := request(ctx, cfg, origin)

				Expect(res.Code).To(Equal(http.StatusNoContent))
				Expect(res.Header().Get("Access-Control-Allow-Origin")).To(Equal("*"))
			},
			Entry("another site", "https://other.test"),
			Entry("a host starting with localhost", "http://localhost.other.test"),
			Entry("a host starting with the loopback address", "http://127.0.0.1.other.test"),
		)
	})
})
