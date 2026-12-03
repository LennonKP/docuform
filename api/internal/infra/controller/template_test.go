package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/lennonkp/api-docuform/internal/application/repository"
	"github.com/lennonkp/api-docuform/internal/application/service"
	"github.com/lennonkp/api-docuform/internal/entity"
	"github.com/lennonkp/api-docuform/internal/infra/ctxkey"
)

type singleTemplateRepository struct {
	repository.TemplateRepository
	template entity.Template
}

func (r *singleTemplateRepository) FindById(_ context.Context, userID, id uuid.UUID) (*entity.Template, error) {
	if userID != r.template.UserId || id != r.template.Id {
		return nil, repository.ErrTemplateNotFound
	}
	return &r.template, nil
}

func (r *singleTemplateRepository) Update(_ context.Context, template *entity.Template) (*entity.Template, error) {
	if template.UserId != r.template.UserId || template.Id != r.template.Id {
		return nil, repository.ErrTemplateNotFound
	}
	r.template.Name = template.Name
	return &r.template, nil
}

func TestTemplateAccessUsesAuthenticatedOwner(t *testing.T) {
	owner, other, id := uuid.New(), uuid.New(), uuid.New()
	repo := &singleTemplateRepository{template: entity.Template{Id: id, UserId: owner, Name: "Original"}}
	controller := NewTemplateController(service.NewTemplateService(repo))
	router := chi.NewRouter()
	router.Get("/{id}", controller.FindById)
	router.Put("/{id}", controller.UpdateTemplate)

	for _, tc := range []struct {
		name   string
		method string
		user   uuid.UUID
		want   int
	}{
		{"owner can read", http.MethodGet, owner, http.StatusOK},
		{"other account cannot read", http.MethodGet, other, http.StatusNotFound},
		{"other account cannot update", http.MethodPut, other, http.StatusNotFound},
		{"owner can update", http.MethodPut, owner, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/"+id.String(), strings.NewReader(`{"name":"Updated"}`))
			req = req.WithContext(ctxkey.SetUserID(req.Context(), tc.user))
			response := httptest.NewRecorder()
			router.ServeHTTP(response, req)
			if response.Code != tc.want {
				t.Fatalf("status = %d, want %d", response.Code, tc.want)
			}
			if tc.method == http.MethodPut && tc.user == other && repo.template.Name != "Original" {
				t.Fatal("the template changed after a rejected request")
			}
		})
	}
}
