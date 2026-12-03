package provider

import (
	"context"
	"crypto/subtle"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	app "github.com/lennonkp/api-docuform/internal/application/provider"
	"github.com/lennonkp/api-docuform/internal/infra/access"
	"time"
)

type SessionProvider struct {
	JWT  *JWTProvider
	Pool *pgxpool.Pool
}

func (p *SessionProvider) GenerateToken(user uuid.UUID, email, name string) (string, error) {
	return p.generate(user, email, name, "")
}
func (p *SessionProvider) GenerateVerifiedToken(user uuid.UUID, email, name, passwordHash string) (string, error) {
	return p.generate(user, email, name, passwordHash)
}
func (p *SessionProvider) generate(user uuid.UUID, email, name, expectedHash string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tx, err := p.Pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	var allowed bool
	var hash string
	if err := tx.QueryRow(ctx, `SELECT NOT blocked AND email_verified_at IS NOT NULL,password_hash FROM users WHERE id=$1 FOR UPDATE`, user).Scan(&allowed, &hash); err != nil {
		return "", err
	}
	if !allowed || (expectedHash != "" && subtle.ConstantTimeCompare([]byte(hash), []byte(expectedHash)) != 1) {
		return "", ErrInvalidToken
	}
	token, err := p.JWT.GenerateToken(user, email, name)
	if err != nil {
		return "", err
	}
	_, err = tx.Exec(ctx, `INSERT INTO auth_sessions(token_hash,user_id,expires_at) VALUES($1,$2,$3)`, access.Hash(token), user, time.Now().Add(p.JWT.TokenDuration()))
	if err != nil {
		return "", err
	}
	return token, tx.Commit(ctx)
}
func (p *SessionProvider) ValidateToken(token string) (*app.TokenClaims, error) {
	claims, err := p.JWT.ValidateToken(token)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var valid bool
	err = p.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM auth_sessions s JOIN users u ON u.id=s.user_id WHERE s.token_hash=$1 AND s.user_id=$2 AND NOT s.revoked AND s.expires_at>now() AND NOT u.blocked)`, access.Hash(token), claims.UserID).Scan(&valid)
	if err != nil {
		return nil, errors.New("session validation unavailable")
	}
	if !valid {
		return nil, ErrInvalidToken
	}
	return claims, nil
}
func (p *SessionProvider) RevokeToken(ctx context.Context, token string) error {
	_, err := p.Pool.Exec(ctx, `UPDATE auth_sessions SET revoked=true WHERE token_hash=$1`, access.Hash(token))
	return err
}
