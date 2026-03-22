package middleware

import (
	"net/http"

	"github.com/lennonkp/api-docuform/internal/application/provider"
	"github.com/lennonkp/api-docuform/internal/infra/controller"
	"github.com/lennonkp/api-docuform/internal/infra/ctxkey"
)

type AuthMiddleware struct {
	tokenProvider provider.TokenProvider
}

func NewAuthMiddleware(tokenProvider provider.TokenProvider) *AuthMiddleware {
	return &AuthMiddleware{tokenProvider: tokenProvider}
}

func (m *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, err := controller.GetTokenFromCookie(r)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		claims, err := m.tokenProvider.ValidateToken(token)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		ctx := ctxkey.SetUserID(r.Context(), claims.UserID)
		ctx = ctxkey.SetEmail(ctx, claims.Email)
		ctx = ctxkey.SetName(ctx, claims.Name)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
