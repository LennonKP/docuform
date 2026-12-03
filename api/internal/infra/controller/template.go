package controller

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/lennonkp/api-docuform/internal/application/dto"
	"github.com/lennonkp/api-docuform/internal/application/repository"
	"github.com/lennonkp/api-docuform/internal/application/service"
	"github.com/lennonkp/api-docuform/internal/infra/ctxkey"
)

type TemplateController struct {
	templateService *service.TemplateService
}

func NewTemplateController(templateService *service.TemplateService) *TemplateController {
	return &TemplateController{templateService: templateService}
}

func (c *TemplateController) CreateTemplate(w http.ResponseWriter, r *http.Request) {
	userId, ok := ctxkey.GetUserID(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var dto dto.CreateTemplateDto
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	template, err := c.templateService.CreateTemplate(r.Context(), userId, &dto)
	if err != nil {
		writeTemplateError(w, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(template)
}

func (c *TemplateController) UpdateTemplate(w http.ResponseWriter, r *http.Request) {
	userId, ok := ctxkey.GetUserID(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	id := chi.URLParam(r, "id")
	var dto dto.UpdateTemplateDto
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	parsedID, err := uuid.Parse(id)
	if err != nil {
		http.Error(w, "invalid template id", http.StatusBadRequest)
		return
	}

	template, err := c.templateService.UpdateTemplate(r.Context(), userId, parsedID, &dto)
	if err != nil {
		writeTemplateError(w, err)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(template)
}

func (c *TemplateController) FindById(w http.ResponseWriter, r *http.Request) {
	userId, ok := ctxkey.GetUserID(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	id := chi.URLParam(r, "id")
	parsedID, err := uuid.Parse(id)
	if err != nil {
		http.Error(w, "invalid template id", http.StatusBadRequest)
		return
	}
	template, err := c.templateService.FindById(r.Context(), userId, parsedID)
	if err != nil {
		writeTemplateError(w, err)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(template)
}

func (c *TemplateController) FindAll(w http.ResponseWriter, r *http.Request) {
	userId, ok := ctxkey.GetUserID(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	templates, err := c.templateService.FindByUserId(r.Context(), userId)
	if err != nil {
		writeTemplateError(w, err)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(templates)
}

func writeTemplateError(w http.ResponseWriter, err error) {
	if errors.Is(err, repository.ErrTemplateNotFound) {
		http.Error(w, "template not found", http.StatusNotFound)
		return
	}
	log.Printf("template request: %v", err)
	http.Error(w, "cannot process template", http.StatusInternalServerError)
}
