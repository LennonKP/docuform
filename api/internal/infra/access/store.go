package access

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const TemplateLimit = 100
const PDFLimit = 100
const ImportPageLimit = 200
const StorageLimit = 100 << 20

var ErrPlanRequired = errors.New("plan_required")
var ErrQuotaExceeded = errors.New("quota_exceeded")
var ErrBusy = errors.New("conversion_in_progress")
var ErrDuplicate = errors.New("request_already_processed")
var ErrInvalidKey = errors.New("invalid_idempotency_key")
var ErrUnavailable = errors.New("temporarily_unavailable")

type Store struct{ Pool *pgxpool.Pool }

func Hash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

type Status struct {
	Plan        string          `json:"plan"`
	Active      bool            `json:"active"`
	ActiveUntil *time.Time      `json:"activeUntil"`
	Kind        string          `json:"kind,omitempty"`
	Permissions map[string]bool `json:"permissions"`
	Quotas      map[string]int  `json:"quotas"`
	Usage       map[string]int  `json:"usage"`
}

func (s *Store) Status(ctx context.Context, user uuid.UUID) (*Status, error) {
	out := &Status{Plan: "individual", Permissions: map[string]bool{"read": true, "write": false, "generate": false, "import": false}, Quotas: map[string]int{"templates": TemplateLimit, "pdf": PDFLimit, "importPages": ImportPageLimit, "storageBytes": StorageLimit}, Usage: map[string]int{}}
	var grant uuid.UUID
	var ends time.Time
	err := s.Pool.QueryRow(ctx, `SELECT id,ends_at,kind FROM account_grants WHERE user_id=$1 AND NOT revoked AND starts_at<=now() AND ends_at>now() ORDER BY (kind='paid') DESC,starts_at DESC LIMIT 1`, user).Scan(&grant, &ends, &out.Kind)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if err == nil {
		out.Active = true
		out.ActiveUntil = &ends
		for _, key := range []string{"write", "generate", "import"} {
			out.Permissions[key] = true
		}
		rows, err := s.Pool.Query(ctx, `SELECT metric,COALESCE(sum(units),0)::int FROM usage_reservations WHERE grant_id=$1 AND (state='completed' OR (state='reserved' AND expires_at>now())) GROUP BY metric`, grant)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var key string
			var n int
			if err = rows.Scan(&key, &n); err != nil {
				return nil, err
			}
			if key == "import_pages" {
				key = "importPages"
			}
			out.Usage[key] = n
		}
		if rows.Err() != nil {
			return nil, rows.Err()
		}
	}
	var count int
	if err = s.Pool.QueryRow(ctx, `SELECT count(*)::int FROM templates WHERE user_id=$1`, user).Scan(&count); err != nil {
		return nil, err
	}
	out.Usage["templates"] = count
	var bytes int
	if err = s.Pool.QueryRow(ctx, `SELECT COALESCE(sum(octet_length(json::text)+octet_length(html)),0)::int FROM templates WHERE user_id=$1`, user).Scan(&bytes); err != nil {
		return nil, err
	}
	out.Usage["storageBytes"] = bytes
	return out, nil
}

// Grant selection and usage reservation run while holding the user's row lock.
// This serializes consumers across all Cloud Run instances.
func (s *Store) Reserve(ctx context.Context, user uuid.UUID, metric string, units int, key, requestHash string) (uuid.UUID, error) {
	if key == "" || len(key) > 128 {
		return uuid.Nil, ErrInvalidKey
	}
	limit := PDFLimit
	if metric == "import_pages" {
		limit = ImportPageLimit
	} else if metric != "pdf" {
		return uuid.Nil, ErrInvalidKey
	}
	if units < 1 || units > limit {
		return uuid.Nil, ErrQuotaExceeded
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer tx.Rollback(ctx)
	var blocked bool
	if err = tx.QueryRow(ctx, `SELECT blocked FROM users WHERE id=$1 FOR UPDATE`, user).Scan(&blocked); err != nil {
		return uuid.Nil, err
	}
	if blocked {
		return uuid.Nil, ErrPlanRequired
	}
	var previous uuid.UUID
	var oldHash, state string
	err = tx.QueryRow(ctx, `SELECT id,request_hash,state FROM usage_reservations WHERE user_id=$1 AND metric=$2 AND idempotency_key=$3`, user, metric, key).Scan(&previous, &oldHash, &state)
	if err == nil {
		if oldHash != requestHash {
			return uuid.Nil, ErrInvalidKey
		}
		return uuid.Nil, ErrDuplicate
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, err
	}
	_, err = tx.Exec(ctx, `UPDATE usage_reservations SET state='released' WHERE user_id=$1 AND state='reserved' AND expires_at<=now()`, user)
	if err != nil {
		return uuid.Nil, err
	}
	var grant uuid.UUID
	err = tx.QueryRow(ctx, `SELECT id FROM account_grants WHERE user_id=$1 AND NOT revoked AND starts_at<=now() AND ends_at>now() ORDER BY (kind='paid') DESC,starts_at DESC LIMIT 1`, user).Scan(&grant)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrPlanRequired
	}
	if err != nil {
		return uuid.Nil, err
	}
	var busy bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM usage_reservations WHERE user_id=$1 AND state='reserved')`, user).Scan(&busy)
	if err != nil {
		return uuid.Nil, err
	}
	if busy {
		return uuid.Nil, ErrBusy
	}
	var used int
	err = tx.QueryRow(ctx, `SELECT COALESCE(sum(units),0)::int FROM usage_reservations WHERE grant_id=$1 AND metric=$2 AND state!='released'`, grant, metric).Scan(&used)
	if err != nil {
		return uuid.Nil, err
	}
	if used+units > limit {
		return uuid.Nil, ErrQuotaExceeded
	}
	id := uuid.New()
	_, err = tx.Exec(ctx, `INSERT INTO usage_reservations(id,user_id,grant_id,metric,units,idempotency_key,request_hash,state,expires_at) VALUES($1,$2,$3,$4,$5,$6,$7,'reserved',now()+interval '10 minutes')`, id, user, grant, metric, units, key, requestHash)
	if err != nil {
		return uuid.Nil, err
	}
	return id, tx.Commit(ctx)
}

func (s *Store) Finish(ctx context.Context, id uuid.UUID, success bool) error {
	state := "released"
	if success {
		state = "completed"
	}
	_, err := s.Pool.Exec(ctx, `UPDATE usage_reservations SET state=$2 WHERE id=$1 AND state='reserved'`, id, state)
	return err
}

func (s *Store) Rate(ctx context.Context, scope, key string, limit int, window time.Duration) (bool, error) {
	bucket := time.Now().UTC().Truncate(window)
	var count int
	err := s.Pool.QueryRow(ctx, `INSERT INTO rate_limits(scope,key_hash,bucket,count) VALUES($1,$2,$3,1) ON CONFLICT(scope,key_hash,bucket) DO UPDATE SET count=rate_limits.count+1 RETURNING count`, scope, Hash(key), bucket).Scan(&count)
	return count <= limit, err
}
