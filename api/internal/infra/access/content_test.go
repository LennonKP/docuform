package access

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestContent(t *testing.T) {
	safe := SanitizeHTML(`<p style="text-align:center">Hello<script>alert(1)</script><img src="https://attacker.example/a" onerror="alert(2)"><a href="javascript:alert(3)">link</a></p>`)
	for _, bad := range []string{"<script", "onerror", "attacker.example", "javascript:"} {
		if strings.Contains(safe, bad) {
			t.Fatal(safe)
		}
	}
	if !strings.Contains(safe, "text-align") {
		t.Fatalf("lost formatting: %s", safe)
	}
	if e := ValidateContent("Document", `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"hello"}]}]}`); e != nil {
		t.Fatal(e)
	}
	for _, value := range []string{`{"type":"script"}`, `{"type":"doc","content":[{"type":"image","attrs":{"src":"https://external.example"}}]}`, `{"type":"doc","content":[{"type":"text","text":"x","marks":[{"type":"link","attrs":{"href":"javascript:alert(1)"}}]}]}`} {
		if ValidateContent("Document", value) == nil {
			t.Fatal("unsafe JSON")
		}
	}
}
func TestOrigin(t *testing.T) {
	t.Setenv("GO_ENV", "production")
	t.Setenv("APP_URL", "https://frontend.example")
	for _, tc := range []struct {
		origin, path, method, kind string
		code                       int
	}{
		{"https://app.example", "/api/templates", "POST", "application/json", 204}, {"https://evil.example", "/api/templates", "POST", "application/json", 403}, {"", "/api/templates", "POST", "application/json", 403}, {"https://app.example", "/api/templates", "POST", "text/plain", 415}, {"", "/api/billing/webhook", "POST", "application/json", 204}, {"", "/api/billing/webhookevil", "POST", "application/json", 403}, {"", "/api/templates", "GET", "", 204},
	} {
		r := httptest.NewRequest(tc.method, "https://app.example"+tc.path, nil)
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("Content-Type", tc.kind)
		w := httptest.NewRecorder()
		SameOrigin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })).ServeHTTP(w, r)
		if w.Code != tc.code {
			t.Fatalf("%+v: %d", tc, w.Code)
		}
	}
	r := httptest.NewRequest("POST", "https://backend.example/api/templates", nil)
	r.Header.Set("Origin", "https://frontend.example")
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	SameOrigin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })).ServeHTTP(w, r)
	if w.Code != 204 {
		t.Fatalf("configured frontend origin: got %d, want 204", w.Code)
	}
}
func TestPasswordPolicy(t *testing.T) {
	if ValidPassword("short") || ValidPassword(strings.Repeat("a", 73)) || !ValidPassword("a long password") {
		t.Fatal("password policy")
	}
}

func TestAccountsSignupClosedBeforeStore(t *testing.T) {
	for _, flag := range []string{"", "false", "TRUE", "1"} {
		t.Setenv("SIGNUP_ENABLED", flag)
		for _, path := range []string{"/api/auth", "/api/auth/"} {
			w := httptest.NewRecorder()
			r := httptest.NewRequest("POST", path, strings.NewReader("not JSON"))
			(&Accounts{}).Signup(w, r)
			if w.Code != 403 || !strings.Contains(w.Body.String(), "signup_closed") || len(w.Result().Cookies()) != 0 {
				t.Fatalf("%s %s: %d %s", flag, path, w.Code, w.Body.String())
			}
		}
	}
}

func TestRecoveryWithoutSMTPDoesNotPromiseDelivery(t *testing.T) {
	t.Setenv("SMTP_HOST", "")
	t.Setenv("SMTP_FROM", "")
	t.Setenv("APP_URL", "")
	w := httptest.NewRecorder()
	(&Accounts{}).Recover(w, httptest.NewRequest("POST", "/auth/recover", strings.NewReader(`{"email":"someone@example.test"}`)))
	if w.Code != 503 || !strings.Contains(w.Body.String(), "mail_unavailable") {
		t.Fatalf("false delivery confirmation: %d %s", w.Code, w.Body.String())
	}
	config := httptest.NewRecorder()
	(&Accounts{}).RecoveryConfig(config, httptest.NewRequest("GET", "/auth/recovery-config", nil))
	if config.Body.String() != "{\"enabled\":false}\n" || config.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("invalid recovery config", config.Body.String())
	}
}
