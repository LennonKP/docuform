package access

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/lennonkp/api-docuform/internal/application/dto"
	"github.com/lennonkp/api-docuform/internal/application/service"
	"github.com/lennonkp/api-docuform/internal/infra/ctxkey"
	"golang.org/x/crypto/bcrypt"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

func NewSecret() (string, error) {
	data := make([]byte, 32)
	if _, err := rand.Read(data); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(data), nil
}
func ValidPassword(password string) bool {
	return utf8.ValidString(password) && utf8.RuneCountInString(password) >= 12 && len(password) <= 72
}

func (s *Store) NewLink(ctx context.Context, user uuid.UUID, purpose string, duration time.Duration) (string, error) {
	token, err := NewSecret()
	if err != nil {
		return "", err
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `UPDATE auth_links SET consumed_at=now() WHERE user_id=$1 AND purpose=$2 AND consumed_at IS NULL`, user, purpose)
	if err != nil {
		return "", err
	}
	_, err = tx.Exec(ctx, `INSERT INTO auth_links(token_hash,user_id,purpose,expires_at) VALUES($1,$2,$3,$4)`, Hash(token), user, purpose, time.Now().Add(duration))
	if err != nil {
		return "", err
	}
	return token, tx.Commit(ctx)
}

func (s *Store) ConsumeLink(ctx context.Context, token, purpose, password string) (uuid.UUID, error) {
	if len(token) != 43 {
		return uuid.Nil, errors.New("invalid link")
	}
	var hashed []byte
	var err error
	if purpose != "verify" {
		if !ValidPassword(password) {
			return uuid.Nil, errors.New("invalid password")
		}
		hashed, err = bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return uuid.Nil, err
		}
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer tx.Rollback(ctx)
	var user uuid.UUID
	err = tx.QueryRow(ctx, `SELECT l.user_id FROM auth_links l JOIN users u ON u.id=l.user_id WHERE l.token_hash=$1 AND l.purpose=$2 AND l.consumed_at IS NULL AND l.expires_at>now() AND NOT u.blocked FOR UPDATE OF u, l`, Hash(token), purpose).Scan(&user)
	if err != nil {
		return uuid.Nil, errors.New("invalid link")
	}
	if purpose == "verify" {
		_, err = tx.Exec(ctx, `UPDATE users SET email_verified_at=now() WHERE id=$1`, user)
	} else {
		_, err = tx.Exec(ctx, `UPDATE users SET password_hash=$2,email_verified_at=now(),updated_at=now() WHERE id=$1`, user, string(hashed))
	}
	if err != nil {
		return uuid.Nil, err
	}
	_, err = tx.Exec(ctx, `UPDATE auth_links SET consumed_at=now() WHERE user_id=$1 AND (token_hash=$2 OR purpose='reset') AND consumed_at IS NULL`, user, Hash(token))
	if err != nil {
		return uuid.Nil, err
	}
	_, err = tx.Exec(ctx, `UPDATE auth_sessions SET revoked=true WHERE user_id=$1`, user)
	if err != nil {
		return uuid.Nil, err
	}
	return user, tx.Commit(ctx)
}

// SMTP must support STARTTLS. Tokens are never written to application logs.
func MailConfigured() bool {
	return os.Getenv("SMTP_HOST") != "" && os.Getenv("SMTP_FROM") != "" && os.Getenv("APP_URL") != ""
}
func SendLink(email, purpose, token string) error {
	if !MailConfigured() {
		return errors.New("mail unavailable")
	}
	recipient, err := mail.ParseAddress(email)
	if err != nil {
		return err
	}
	from, err := mail.ParseAddress(os.Getenv("SMTP_FROM"))
	if err != nil {
		return err
	}
	host := os.Getenv("SMTP_HOST")
	port := os.Getenv("SMTP_PORT")
	if port == "" {
		port = "587"
	}
	if _, err = strconv.Atoi(port); err != nil {
		return err
	}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), 10*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(20 * time.Second))
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer client.Close()
	if err = client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
		return err
	}
	if username := os.Getenv("SMTP_USERNAME"); username != "" {
		if err = client.Auth(smtp.PlainAuth("", username, os.Getenv("SMTP_PASSWORD"), host)); err != nil {
			return err
		}
	}
	if err = client.Mail(from.Address); err != nil {
		return err
	}
	if err = client.Rcpt(recipient.Address); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	message := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: Docuform: acesso a sua conta\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nUse este link para continuar. Ele expira e funciona uma unica vez.\r\n%s/auth/access#purpose=%s&token=%s\r\n", from.Address, recipient.Address, strings.TrimRight(os.Getenv("APP_URL"), "/"), purpose, token)
	if _, err = writer.Write([]byte(message)); err != nil {
		return err
	}
	if err = writer.Close(); err != nil {
		return err
	}
	return client.Quit()
}

type Accounts struct {
	Store *Store
	Users *service.UserService
}

func (a *Accounts) RecoveryConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(map[string]bool{"enabled": MailConfigured()})
}
func (a *Accounts) Recover(w http.ResponseWriter, r *http.Request) {
	if !MailConfigured() {
		Error(w, 503, "mail_unavailable")
		return
	}
	if !a.limitPublic(w, r, "recover_global", 50) {
		return
	}
	var input struct {
		Email   string `json:"email"`
		Purpose string `json:"purpose"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input) != nil {
		Error(w, 400, "invalid_request")
		return
	}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	allowed, err := a.Store.Rate(r.Context(), "recover", email, 3, time.Hour)
	if err != nil {
		StoreError(w, err)
		return
	}
	if allowed && MailConfigured() {
		var user uuid.UUID
		err = a.Store.Pool.QueryRow(r.Context(), `SELECT id FROM users WHERE email=$1 AND NOT blocked`, email).Scan(&user)
		if err == nil {
			purpose := "reset"
			duration := 15 * time.Minute
			if input.Purpose == "verify" {
				purpose = "verify"
				duration = 24 * time.Hour
			}
			token, err := a.Store.NewLink(r.Context(), user, purpose, duration)
			if err == nil {
				_ = SendLink(email, purpose, token)
			}
		}
	}
	w.WriteHeader(202)
	json.NewEncoder(w).Encode(map[string]string{"message": "Se a conta puder receber o link, enviaremos instruções por e-mail."})
}
func (a *Accounts) Accept(w http.ResponseWriter, r *http.Request) {
	if !a.limitPublic(w, r, "accept_global", 100) {
		return
	}
	var input struct {
		Token    string `json:"token"`
		Purpose  string `json:"purpose"`
		Password string `json:"password"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input) != nil {
		Error(w, 400, "invalid_request")
		return
	}
	if input.Purpose != "invite" && input.Purpose != "reset" && input.Purpose != "verify" {
		Error(w, 400, "invalid_link")
		return
	}
	allowed, err := a.Store.Rate(r.Context(), "accept_link", input.Token, 5, time.Hour)
	if err != nil {
		StoreError(w, err)
		return
	}
	if !allowed {
		Error(w, 429, "rate_limited")
		return
	}
	_, err = a.Store.ConsumeLink(r.Context(), input.Token, input.Purpose, input.Password)
	if err != nil {
		Error(w, 400, "invalid_link_or_password")
		return
	}
	w.WriteHeader(204)
}
func (a *Accounts) ChangePassword(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Current  string `json:"currentPassword"`
		Password string `json:"password"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input) != nil || !ValidPassword(input.Password) {
		Error(w, 400, "invalid_password")
		return
	}
	user, ok := ctxkey.GetUserID(r.Context())
	if !ok {
		Error(w, 401, "unauthorized")
		return
	}
	allowed, err := a.Store.Rate(r.Context(), "change_password", user.String(), 5, time.Hour)
	if err != nil {
		StoreError(w, err)
		return
	}
	if !allowed {
		Error(w, 429, "rate_limited")
		return
	}
	tx, err := a.Store.Pool.Begin(r.Context())
	if err != nil {
		StoreError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	var hash string
	if err = tx.QueryRow(r.Context(), `SELECT password_hash FROM users WHERE id=$1 AND NOT blocked FOR UPDATE`, user).Scan(&hash); err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(input.Current)) != nil {
		Error(w, 401, "invalid_credentials")
		return
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		StoreError(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `UPDATE users SET password_hash=$2,updated_at=now() WHERE id=$1`, user, string(hashed))
	if err == nil {
		_, err = tx.Exec(r.Context(), `UPDATE auth_sessions SET revoked=true WHERE user_id=$1`, user)
	}
	if err == nil {
		_, err = tx.Exec(r.Context(), `UPDATE auth_links SET consumed_at=now() WHERE user_id=$1 AND consumed_at IS NULL`, user)
	}
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		StoreError(w, err)
		return
	}
	w.WriteHeader(204)
}
func (a *Accounts) Signup(w http.ResponseWriter, r *http.Request) {
	if os.Getenv("SIGNUP_ENABLED") != "true" {
		Error(w, 403, "signup_closed")
		return
	}
	if !MailConfigured() {
		Error(w, 503, "mail_unavailable")
		return
	}
	var input dto.SignupDto
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input) != nil || !ValidPassword(input.Password) {
		Error(w, 400, "invalid_signup")
		return
	}
	allowed, err := a.Store.Rate(r.Context(), "signup_global", "all", 20, time.Hour)
	if err != nil {
		StoreError(w, err)
		return
	}
	if !allowed {
		Error(w, 429, "rate_limited")
		return
	}
	user, err := a.Users.Signup(r.Context(), &input)
	if err != nil {
		if errors.Is(err, service.ErrEmailAlreadyInUse) {
			w.WriteHeader(202)
			return
		}
		if errors.Is(err, service.ErrInvalidSignup) {
			Error(w, 400, "invalid_signup")
			return
		}
		StoreError(w, err)
		return
	}
	token, err := a.Store.NewLink(r.Context(), user.Id, "verify", 24*time.Hour)
	if err != nil {
		StoreError(w, err)
		return
	}
	if err = SendLink(user.Email, "verify", token); err != nil {
		Error(w, 503, "mail_unavailable")
		return
	}
	w.WriteHeader(202)
	json.NewEncoder(w).Encode(map[string]string{"message": "Verifique seu e-mail antes de entrar."})
}

// A shared ceiling prevents attackers from bypassing token/email buckets with
// random identifiers. Low-traffic deployment deliberately uses a global limit.
func (a *Accounts) limitPublic(w http.ResponseWriter, r *http.Request, scope string, limit int) bool {
	allowed, err := a.Store.Rate(r.Context(), scope, "all", limit, time.Hour)
	if err != nil {
		StoreError(w, err)
		return false
	}
	if !allowed {
		w.Header().Set("Retry-After", "3600")
		Error(w, 429, "rate_limited")
		return false
	}
	return true
}
