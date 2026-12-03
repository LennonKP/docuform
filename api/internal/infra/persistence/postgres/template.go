package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lennonkp/api-docuform/internal/application/repository"
	"github.com/lennonkp/api-docuform/internal/entity"
	"github.com/lennonkp/api-docuform/internal/infra/access"
)

type TemplateRepository struct {
	conn *pgxpool.Pool
}

func NewTemplateRepository(conn *pgxpool.Pool) repository.TemplateRepository {
	return &TemplateRepository{conn: conn}
}

func (r *TemplateRepository) Create(ctx context.Context, template *entity.Template) error {
	tx, err := r.conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var count int
	if err = requireActiveLocked(ctx, tx, template.UserId); err != nil {
		return err
	}
	if err = tx.QueryRow(ctx, `SELECT count(*)::int FROM templates WHERE user_id=$1`, template.UserId).Scan(&count); err != nil {
		return err
	}
	var bytes int64
	if err = tx.QueryRow(ctx, `SELECT COALESCE(sum(octet_length(json::text)+octet_length(html)),0)::bigint FROM templates WHERE user_id=$1`, template.UserId).Scan(&bytes); err != nil {
		return err
	}
	if bytes+int64(len(template.Json)+len(template.Html)) > access.StorageLimit {
		return repository.ErrQuotaExceeded
	}
	if count >= access.TemplateLimit {
		return repository.ErrQuotaExceeded
	}
	query := `
		INSERT INTO templates (id, user_id, name, html, json, created_at, updated_at) 
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err = tx.Exec(ctx, query,
		template.Id,
		template.UserId,
		template.Name,
		template.Html,
		template.Json,
		template.CreatedAt,
		template.UpdatedAt,
	)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *TemplateRepository) Update(ctx context.Context, userID, id uuid.UUID, template *entity.Template) error {
	tx, err := r.conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err = requireActiveLocked(ctx, tx, userID); err != nil {
		return err
	}
	var bytes int64
	if err = tx.QueryRow(ctx, `SELECT COALESCE(sum(octet_length(json::text)+octet_length(html)),0)::bigint FROM templates WHERE user_id=$1 AND id!=$2`, userID, id).Scan(&bytes); err != nil {
		return err
	}
	if bytes+int64(len(template.Json)+len(template.Html)) > access.StorageLimit {
		return repository.ErrQuotaExceeded
	}

	query := `
		UPDATE templates 
		SET name = $2, html = $3, json = $4, updated_at = $5 
		WHERE id = $1 AND user_id = $6
	`
	result, err := tx.Exec(ctx, query,
		id,
		template.Name,
		template.Html,
		template.Json,
		time.Now(),
		userID,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return tx.Commit(ctx)
}

func (r *TemplateRepository) FindById(ctx context.Context, userID, id uuid.UUID) (*entity.Template, error) {
	query := `
		SELECT id, user_id, name, html, json, created_at, updated_at 
		FROM templates 
		WHERE id = $1 AND user_id = $2
	`
	var template entity.Template
	err := r.conn.QueryRow(ctx, query, id, userID).Scan(
		&template.Id,
		&template.UserId,
		&template.Name,
		&template.Html,
		&template.Json,
		&template.CreatedAt,
		&template.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("%w: template", repository.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	return &template, nil
}

func (r *TemplateRepository) FindAll(ctx context.Context) ([]entity.Template, error) {
	query := `
		SELECT id, user_id, name, html, json, created_at, updated_at 
		FROM templates 
		ORDER BY created_at DESC
	`
	rows, err := r.conn.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var templates []entity.Template
	for rows.Next() {
		var template entity.Template
		err := rows.Scan(
			&template.Id,
			&template.UserId,
			&template.Name,
			&template.Html,
			&template.Json,
			&template.CreatedAt,
			&template.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		templates = append(templates, template)
	}
	return templates, nil
}

func (r *TemplateRepository) FindByUserId(ctx context.Context, userId uuid.UUID) ([]entity.Template, error) {
	query := `
		SELECT id, user_id, name, html, json, created_at, updated_at 
		FROM templates 
		WHERE user_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.conn.Query(ctx, query, userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var templates []entity.Template
	for rows.Next() {
		var template entity.Template
		err := rows.Scan(
			&template.Id,
			&template.UserId,
			&template.Name,
			&template.Html,
			&template.Json,
			&template.CreatedAt,
			&template.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		templates = append(templates, template)
	}
	return templates, nil
}

func (r *TemplateRepository) Delete(ctx context.Context, userID, id uuid.UUID) error {
	tx, err := r.conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err = requireActiveLocked(ctx, tx, userID); err != nil {
		return err
	}
	result, err := tx.Exec(ctx, `DELETE FROM templates WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return tx.Commit(ctx)
}

func requireActiveLocked(ctx context.Context, tx pgx.Tx, user uuid.UUID) error {
	var blocked bool
	if err := tx.QueryRow(ctx, `SELECT blocked FROM users WHERE id=$1 FOR UPDATE`, user).Scan(&blocked); err != nil {
		return err
	}
	var active bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM account_grants WHERE user_id=$1 AND NOT revoked AND starts_at<=now() AND ends_at>now())`, user).Scan(&active); err != nil {
		return err
	}
	if blocked || !active {
		return access.ErrPlanRequired
	}
	return nil
}
