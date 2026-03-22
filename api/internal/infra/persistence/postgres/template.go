package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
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

func (r *TemplateRepository) Update(ctx context.Context, id uuid.UUID, template *entity.Template) error {
	query := `
		UPDATE templates 
		SET name = $2, html = $3, json = $4, updated_at = $5 
		WHERE id = $1
	`
	_, err := r.conn.Exec(ctx, query,
		id,
		template.Name,
		template.Html,
		template.Json,
		time.Now(),
	)
	if err != nil {
		return err
	}
	return nil
}

func (r *TemplateRepository) FindById(ctx context.Context, id uuid.UUID) (*entity.Template, error) {
	query := `
		SELECT id, user_id, name, html, json, created_at, updated_at 
		FROM templates 
		WHERE id = $1
	`
	var template entity.Template
	err := r.conn.QueryRow(ctx, query, id).Scan(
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
