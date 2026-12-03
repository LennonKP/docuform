package controller

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/lennonkp/api-docuform/internal/application/dto"
	"github.com/lennonkp/api-docuform/internal/application/service"
)

type AuthController struct {
	authService   *service.AuthService
	secureCookie  bool
	tokenDuration time.Duration
	signupEnabled bool
}

type AuthResponse struct {
	User UserResponse `json:"user"`
}

type UserResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

const cookieName = "docu_auth_token"

func NewAuthController(authService *service.AuthService, tokenDuration time.Duration) *AuthController {
	return &AuthController{
		authService:   authService,
		secureCookie:  os.Getenv("GO_ENV") == "production",
		tokenDuration: tokenDuration,
		signupEnabled: os.Getenv("SIGNUP_ENABLED") == "true",
	}
}

func (c *AuthController) Signup(w http.ResponseWriter, r *http.Request) {
	if !c.signupEnabled {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(map[string]string{"code": "signup_closed", "message": "Novos cadastros temporariamente indisponíveis."})
		return
	}
	var signupDto dto.SignupDto
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&signupDto); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := c.authService.Signup(r.Context(), &signupDto)
	if err != nil {
		if errors.Is(err, service.ErrEmailAlreadyInUse) {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		if errors.Is(err, service.ErrInvalidSignup) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "could not create account", http.StatusInternalServerError)
		return
	}

	c.SetAuthCookie(w, result.Token)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(AuthResponse{
		User: UserResponse{
			ID:    result.User.Id.String(),
			Email: result.User.Email,
			Name:  result.User.Name,
		},
	})
}

func (c *AuthController) PublicConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(map[string]bool{"signupEnabled": c.signupEnabled})
}

func (c *AuthController) Signin(w http.ResponseWriter, r *http.Request) {
	var signinDto dto.SigninDto
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&signinDto); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := c.authService.Login(r.Context(), &signinDto)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) || errors.Is(err, service.ErrInvalidPassword) {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}
		http.Error(w, "authentication unavailable or account not verified", http.StatusServiceUnavailable)
		return
	}

	c.SetAuthCookie(w, result.Token)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(AuthResponse{
		User: UserResponse{
			ID:    result.User.Id.String(),
			Email: result.User.Email,
			Name:  result.User.Name,
		},
	})
}

func (c *AuthController) Me(w http.ResponseWriter, r *http.Request) {
	token, err := GetTokenFromCookie(r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	claims, err := c.authService.ValidateToken(token)
	if err != nil {
		c.ClearAuthCookie(w)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(AuthResponse{
		User: UserResponse{
			ID:    claims.UserID.String(),
			Email: claims.Email,
			Name:  claims.Name,
		},
	})
}

func (c *AuthController) Logout(w http.ResponseWriter, r *http.Request) {
	if token, err := GetTokenFromCookie(r); err == nil {
		if err = c.authService.RevokeToken(r.Context(), token); err != nil {
			http.Error(w, "session revocation unavailable", 503)
			return
		}
	}
	c.ClearAuthCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (c *AuthController) getSameSite() http.SameSite {
	return http.SameSiteLaxMode
}

func (c *AuthController) SetAuthCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   c.secureCookie,
		SameSite: c.getSameSite(),
		MaxAge:   int(c.tokenDuration.Seconds()),
	})
}

func (c *AuthController) ClearAuthCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   c.secureCookie,
		SameSite: c.getSameSite(),
		MaxAge:   -1,
	})
}

// GetTokenFromCookie extracts the auth token from the request cookie
func GetTokenFromCookie(r *http.Request) (string, error) {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return "", err
	}
	return cookie.Value, nil
}
