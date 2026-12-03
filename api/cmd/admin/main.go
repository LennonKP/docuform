// Docuform administrative operations run locally or as a private Cloud Run job.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lennonkp/api-docuform/internal/infra/access"
	"golang.org/x/crypto/bcrypt"
	"net/mail"
	"net/url"
	"os"
	"strings"
	"time"
)

func main() {
	action := flag.String("action", "", "invite, grant, block, or cleanup")
	email := flag.String("email", "", "account email")
	name := flag.String("name", "", "display name for a new invite")
	days := flag.Int("days", 30, "pilot duration in days (1-90)")
	output := flag.String("output", "", "private file for invite URL; never logs the token")
	appURL := flag.String("app-url", "", "public application URL")
	flag.Parse()
	if *days < 1 || *days > 90 {
		panic("invalid pilot duration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		panic(err)
	}
	defer pool.Close()
	store := &access.Store{Pool: pool}
	address := strings.ToLower(strings.TrimSpace(*email))
	if *action == "cleanup" {
		_, err = pool.Exec(ctx, `DELETE FROM rate_limits WHERE bucket<now()-interval '2 days'; DELETE FROM auth_sessions WHERE expires_at<now()-interval '7 days'; DELETE FROM auth_links WHERE expires_at<now()-interval '7 days'`)
		if err != nil {
			panic(err)
		}
		fmt.Println("Expired operational records cleaned.")
		return
	}
	parsedEmail, parseErr := mail.ParseAddress(address)
	if parseErr != nil || parsedEmail.Address != address {
		panic("valid email required")
	}
	var inviteFile *os.File
	if *action == "invite" {
		parsedURL, err := url.Parse(*appURL)
		localHTTP := err == nil && os.Getenv("GO_ENV") == "development" && parsedURL.Scheme == "http" && (parsedURL.Hostname() == "localhost" || parsedURL.Hostname() == "127.0.0.1")
		if err != nil || (parsedURL.Scheme != "https" && !localHTTP) || parsedURL.Host == "" || parsedURL.User != nil || parsedURL.RawQuery != "" || parsedURL.Fragment != "" {
			panic("valid HTTPS app-url required")
		}
		if strings.TrimSpace(*name) == "" || len(*name) > 255 {
			panic("name required (maximum 255 bytes)")
		}
		inviteFile, err = os.OpenFile(*output, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			panic("cannot create private invite file")
		}
		defer inviteFile.Close()
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		panic(err)
	}
	defer tx.Rollback(ctx)
	var user uuid.UUID
	if *action == "invite" {
		if *output == "" || *appURL == "" || strings.TrimSpace(*name) == "" {
			panic("invite requires name, app-url and private output file")
		}
		secret, err := access.NewSecret()
		if err != nil {
			panic(err)
		}
		password, err := bcrypt.GenerateFromPassword([]byte(secret), bcrypt.DefaultCost)
		if err != nil {
			panic(err)
		}
		_, err = tx.Exec(ctx, `INSERT INTO users(id,name,email,password_hash) VALUES($1,$2,$3,$4) ON CONFLICT(email) DO NOTHING`, uuid.New(), strings.TrimSpace(*name), address, string(password))
		if err != nil {
			panic(err)
		}
	}
	if err = tx.QueryRow(ctx, `SELECT id FROM users WHERE email=$1 FOR UPDATE`, address).Scan(&user); err != nil {
		panic(err)
	}
	switch *action {
	case "invite", "grant":
		_, err = tx.Exec(ctx, `UPDATE account_grants SET revoked=true WHERE user_id=$1 AND kind='pilot'`, user)
		if err != nil {
			panic(err)
		}
		_, err = tx.Exec(ctx, `INSERT INTO account_grants(id,user_id,kind,starts_at,ends_at) VALUES($1,$2,'pilot',now(),$3)`, uuid.New(), user, time.Now().Add(time.Duration(*days)*24*time.Hour))
		if err != nil {
			panic(err)
		}
	case "block":
		_, err = tx.Exec(ctx, `UPDATE users SET blocked=true WHERE id=$1`, user)
		if err == nil {
			_, err = tx.Exec(ctx, `UPDATE auth_sessions SET revoked=true WHERE user_id=$1`, user)
		}
		if err != nil {
			panic(err)
		}
	default:
		panic("unknown action")
	}
	if err = tx.Commit(ctx); err != nil {
		panic(err)
	}
	if *action == "invite" {
		token, err := store.NewLink(ctx, user, "invite", 24*time.Hour)
		if err != nil {
			panic(err)
		}
		err = json.NewEncoder(inviteFile).Encode(map[string]string{"email": address, "url": strings.TrimRight(*appURL, "/") + "/auth/access#purpose=invite&token=" + token, "expiresAt": time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339)})
		if err != nil {
			panic(err)
		}
		fmt.Println("Invite saved to the private output file; public signup remains closed.")
	} else {
		fmt.Println("Administrative action completed.")
	}
}
