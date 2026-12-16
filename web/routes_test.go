package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/qxuken/short/internal/config"
)

func TestFormOriginChecks(t *testing.T) {
	router := chi.NewRouter()
	router.Group(WebRouter(&config.Config{}, nil, nil))

	for _, tc := range []struct {
		name, route, site, origin string
		want                      int
	}{
		{"login form", "/login", "same-origin", "https://example.com", http.StatusOK},
		{"cross-site login", "/login", "cross-site", "https://other.example", http.StatusForbidden},
		{"cross-origin link form", "/", "", "https://other.example", http.StatusForbidden},
		{"same-origin link form reaches login redirect", "/", "", "https://example.com", http.StatusFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "https://example.com"+tc.route, nil)
			req.Header.Set("Origin", tc.origin)
			if tc.site != "" {
				req.Header.Set("Sec-Fetch-Site", tc.site)
			}
			res := httptest.NewRecorder()
			router.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Errorf("got status %d, want %d", res.Code, tc.want)
			}
		})
	}
}
