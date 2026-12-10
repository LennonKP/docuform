package access

import (
	"bytes"
	"encoding/json"
	"errors"
	"github.com/lennonkp/api-docuform/internal/infra/ctxkey"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

func Error(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"code": code})
}

func StoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrPlanRequired):
		Error(w, 403, "plan_required")
	case errors.Is(err, ErrQuotaExceeded):
		Error(w, 429, "quota_exceeded")
	case errors.Is(err, ErrBusy):
		Error(w, 409, "conversion_in_progress")
	case errors.Is(err, ErrDuplicate):
		Error(w, 409, "request_already_processed")
	case errors.Is(err, ErrInvalidKey):
		Error(w, 400, "invalid_idempotency_key")
	case errors.Is(err, ErrUnavailable):
		Error(w, 503, "temporarily_unavailable")
	default:
		Error(w, 503, "temporarily_unavailable")
	}
}

func (s *Store) Account(w http.ResponseWriter, r *http.Request) {
	user, ok := ctxkey.GetUserID(r.Context())
	if !ok {
		Error(w, 401, "unauthorized")
		return
	}
	status, err := s.Status(r.Context(), user)
	if err != nil {
		StoreError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(status)
}

func (s *Store) RequireWrite(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			next.ServeHTTP(w, r)
			return
		}
		user, ok := ctxkey.GetUserID(r.Context())
		if !ok {
			Error(w, 401, "unauthorized")
			return
		}
		status, err := s.Status(r.Context(), user)
		if err != nil {
			StoreError(w, err)
			return
		}
		if !status.Active {
			StoreError(w, ErrPlanRequired)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Store) LimitLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		peer, _, _ := net.SplitHostPort(r.RemoteAddr)
		allowed, err := s.Rate(r.Context(), "login_peer", peer, 100, 15*time.Minute)
		if err != nil {
			StoreError(w, err)
			return
		}
		if !allowed {
			w.Header().Set("Retry-After", "900")
			Error(w, 429, "rate_limited")
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			Error(w, 400, "invalid_request")
			return
		}
		var input struct {
			Email string `json:"email"`
		}
		_ = json.Unmarshal(body, &input)
		allowed, err = s.Rate(r.Context(), "login_account", strings.ToLower(strings.TrimSpace(input.Email)), 10, 15*time.Minute)
		if err != nil {
			StoreError(w, err)
			return
		}
		if !allowed {
			w.Header().Set("Retry-After", "900")
			Error(w, 429, "rate_limited")
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		next.ServeHTTP(w, r)
	})
}

// Never trust arbitrary X-Forwarded-For as an identity. The account limiter is
// shared in Postgres; peer limiting is conservative when behind Cloud Run.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if os.Getenv("GO_ENV") == "production" {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000")
			w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src 'self' https://fonts.gstatic.com; img-src 'self' data: blob:; connect-src 'self'; frame-src 'self'; frame-ancestors 'none'; base-uri 'self'; object-src 'none'; form-action 'self'")
		}
		next.ServeHTTP(w, r)
	})
}

func SameOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" || r.Method == "HEAD" || r.Method == "OPTIONS" || r.URL.Path == "/api/billing/webhook" {
			next.ServeHTTP(w, r)
			return
		}
		origin := r.Header.Get("Origin")
		if origin != "" {
			parsed, err := url.Parse(origin)
			allowed := err == nil && (parsed.Scheme == "https" || parsed.Scheme == "http") && strings.EqualFold(parsed.Host, r.Host)
			if !allowed && err == nil && parsed.Scheme == "https" {
				allowed = origin == strings.TrimRight(os.Getenv("APP_URL"), "/")
			}
			if !allowed && os.Getenv("GO_ENV") != "production" {
				for _, configured := range strings.Split(os.Getenv("FRONTEND_URL"), ",") {
					if strings.TrimSpace(configured) == origin {
						allowed = true
					}
				}
			}
			if !allowed {
				Error(w, 403, "invalid_origin")
				return
			}
		} else if os.Getenv("GO_ENV") == "production" {
			Error(w, 403, "invalid_origin")
			return
		}
		kind, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if r.URL.Path != "/api/imports" && kind != "application/json" {
			Error(w, 415, "unsupported_content_type")
			return
		}
		next.ServeHTTP(w, r)
	})
}
