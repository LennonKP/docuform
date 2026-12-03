package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/lennonkp/api-docuform/internal/application/dto"
	"github.com/lennonkp/api-docuform/internal/application/repository"
	"github.com/lennonkp/api-docuform/internal/entity"
)

type templateRepositoryStub struct {
	templates map[uuid.UUID]*entity.Template
}

func newTemplateRepositoryStub() *templateRepositoryStub {
	return &templateRepositoryStub{templates: make(map[uuid.UUID]*entity.Template)}
}

func (r *templateRepositoryStub) Create(_ context.Context, template *entity.Template) error {
	r.templates[template.Id] = template
	return nil
}

func (r *templateRepositoryStub) Update(_ context.Context, userID, id uuid.UUID, template *entity.Template) error {
	current, ok := r.templates[id]
	if !ok || current.UserId != userID {
		return repository.ErrNotFound
	}
	r.templates[id] = template
	return nil
}

func (r *templateRepositoryStub) FindById(_ context.Context, userID, id uuid.UUID) (*entity.Template, error) {
	template, ok := r.templates[id]
	if !ok || template.UserId != userID {
		return nil, repository.ErrNotFound
	}
	return template, nil
}

func (r *templateRepositoryStub) FindAll(context.Context) ([]entity.Template, error) {
	return nil, nil
}

func (r *templateRepositoryStub) FindByUserId(_ context.Context, userID uuid.UUID) ([]entity.Template, error) {
	var result []entity.Template
	for _, template := range r.templates {
		if template.UserId == userID {
			result = append(result, *template)
		}
	}
	return result, nil
}

func TestTemplateServiceScopesReadAndUpdateToOwner(t *testing.T) {
	ownerID := uuid.New()
	otherID := uuid.New()
	template := &entity.Template{Id: uuid.New(), UserId: ownerID, Name: "Owned"}
	repo := newTemplateRepositoryStub()
	repo.templates[template.Id] = template
	service := NewTemplateService(repo)

	if _, err := service.FindById(context.Background(), otherID, template.Id); !errors.Is(err, ErrTemplateNotFound) {
		t.Fatalf("FindById() as another user error = %v, want %v", err, ErrTemplateNotFound)
	}
	if _, err := service.UpdateTemplate(context.Background(), otherID, template.Id, &dto.UpdateTemplateDto{Name: "Stolen"}); !errors.Is(err, ErrTemplateNotFound) {
		t.Fatalf("UpdateTemplate() as another user error = %v, want %v", err, ErrTemplateNotFound)
	}
	if template.Name != "Owned" {
		t.Fatalf("template was modified by another user: name = %q", template.Name)
	}

	if _, err := service.FindById(context.Background(), ownerID, template.Id); err != nil {
		t.Fatalf("FindById() as owner error = %v", err)
	}
}

func (r *templateRepositoryStub) Delete(_ context.Context, userID, id uuid.UUID) error { return nil }
