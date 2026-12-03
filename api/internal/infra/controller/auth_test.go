package controller

import (
	"github.com/go-chi/chi/v5"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type forbiddenBody struct{ t *testing.T }

func (b forbiddenBody) Read([]byte) (int, error) {
	b.t.Fatal("closed signup read the request body")
	return 0, nil
}
func (b forbiddenBody) Close() error { return nil }

func TestClosedSignupDoesNotReadBodyOrRequireService(t *testing.T) {
	for _, setting := range []string{"", "false", "TRUE", "1"} {
		t.Run(setting, func(t *testing.T) {
			t.Setenv("SIGNUP_ENABLED", setting)
			c := NewAuthController(nil, time.Hour)
			router := chi.NewRouter()
			router.Post("/auth", c.Signup)
			router.Route("/auth", func(r chi.Router) { r.Post("/", c.Signup) })
			for _, path := range []string{"/auth", "/auth/"} {
				req := httptest.NewRequest(http.MethodPost, path, nil)
				req.Body = forbiddenBody{t}
				res := httptest.NewRecorder()
				router.ServeHTTP(res, req)
				if res.Code != 403 {
					t.Fatalf("%s status=%d", path, res.Code)
				}
				if len(res.Result().Cookies()) != 0 {
					t.Fatal("closed signup set a cookie")
				}
				if res.Body.String() != "{\"code\":\"signup_closed\",\"message\":\"Novos cadastros temporariamente indisponíveis.\"}\n" {
					t.Fatalf("unexpected response %s", res.Body.String())
				}
			}
		})
	}
}

func TestPublicConfigOnlyExposesSignupFlag(t *testing.T) {
	for _, setting := range []string{"false", "true"} {
		t.Run(setting, func(t *testing.T) {
			t.Setenv("SIGNUP_ENABLED", setting)
			c := NewAuthController(nil, time.Hour)
			res := httptest.NewRecorder()
			c.PublicConfig(res, httptest.NewRequest(http.MethodGet, "/public/config", nil))
			if res.Body.String() != "{\"signupEnabled\":"+setting+"}\n" {
				t.Fatal(res.Body.String())
			}
			if res.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("config can be cached")
			}
		})
	}
}
