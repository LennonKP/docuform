package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/lennonkp/api-docuform/internal/entity"
)

type TemplateRepository interface {
	Create(ctx context.Context, template *entity.Template) error
	Update(ctx context.Context, id uuid.UUID, template *entity.Template) error
	FindById(ctx context.Context, id uuid.UUID) (*entity.Template, error)
	FindAll(ctx context.Context) ([]entity.Template, error)
	FindByUserId(ctx context.Context, userId uuid.UUID) ([]entity.Template, error)
}
