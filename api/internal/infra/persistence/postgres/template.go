package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lennonkp/api-docuform/internal/application/repository"
	"github.com/lennonkp/api-docuform/internal/entity"
)

type TemplateRepository struct {
	conn *pgxpool.Pool
}

func NewTemplateRepository(conn *pgxpool.Pool) repository.TemplateRepository {
	return &TemplateRepository{conn: conn}
}

func (r *TemplateRepository) Create(ctx context.Context, template *entity.Template) error {
	query := `
		INSERT INTO templates (id, user_id, name, html, json, created_at, updated_at) 
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.conn.Exec(ctx, query,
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
	return nil
}

func (r *TemplateRepository) Update(ctx context.Context, template *entity.Template) (*entity.Template, error) {
	query := `
		UPDATE templates
		SET name = $3, html = $4, json = $5, updated_at = $6
		WHERE id = $1 AND user_id = $2
		RETURNING id, user_id, name, html, json, created_at, updated_at
	`
	return readTemplate(r.conn.QueryRow(ctx, query,
		template.Id, template.UserId, template.Name, template.Html, template.Json, template.UpdatedAt,
	))
}

func (r *TemplateRepository) FindById(ctx context.Context, userId, id uuid.UUID) (*entity.Template, error) {
	query := `
		SELECT id, user_id, name, html, json, created_at, updated_at
		FROM templates
		WHERE id = $1 AND user_id = $2
	`
	return readTemplate(r.conn.QueryRow(ctx, query, id, userId))
}

func readTemplate(row pgx.Row) (*entity.Template, error) {
	var template entity.Template
	err := row.Scan(
		&template.Id, &template.UserId, &template.Name, &template.Html,
		&template.Json, &template.CreatedAt, &template.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrTemplateNotFound
	}
	if err != nil {
		return nil, err
	}
	return &template, nil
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
	return templates, rows.Err()
}
