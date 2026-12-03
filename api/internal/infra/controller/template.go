package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/lennonkp/api-docuform/internal/application/dto"
	"github.com/lennonkp/api-docuform/internal/application/repository"
	"github.com/lennonkp/api-docuform/internal/application/service"
	"github.com/lennonkp/api-docuform/internal/infra/access"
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
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&dto); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := access.ValidateContent(dto.Name, dto.Json); err != nil {
		access.Error(w, 400, "invalid_document")
		return
	}
	dto.Html = access.SanitizeHTML(dto.Html)
	template, err := c.templateService.CreateTemplate(r.Context(), userId, &dto)
	if err != nil {
		if errors.Is(err, access.ErrPlanRequired) {
			access.StoreError(w, err)
			return
		}
		if errors.Is(err, repository.ErrQuotaExceeded) {
			access.StoreError(w, access.ErrQuotaExceeded)
			return
		}
		http.Error(w, "operation failed", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(template)
}

func (c *TemplateController) UpdateTemplate(w http.ResponseWriter, r *http.Request) {
	userID, ok := ctxkey.GetUserID(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	id := chi.URLParam(r, "id")
	var dto dto.UpdateTemplateDto
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&dto); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	parsedID, err := uuid.Parse(id)
	if err != nil {
		http.Error(w, "invalid template id", http.StatusBadRequest)
		return
	}

	if err := access.ValidateContent(dto.Name, dto.Json); err != nil {
		access.Error(w, 400, "invalid_document")
		return
	}
	dto.Html = access.SanitizeHTML(dto.Html)
	template, err := c.templateService.UpdateTemplate(r.Context(), userID, parsedID, &dto)
	if err != nil {
		if errors.Is(err, access.ErrPlanRequired) {
			access.StoreError(w, err)
			return
		}
		if errors.Is(err, repository.ErrQuotaExceeded) {
			access.StoreError(w, access.ErrQuotaExceeded)
			return
		}
		if errors.Is(err, service.ErrTemplateNotFound) {
			http.Error(w, "template not found", http.StatusNotFound)
			return
		}
		http.Error(w, "operation failed", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(template)
}

func (c *TemplateController) FindById(w http.ResponseWriter, r *http.Request) {
	userID, ok := ctxkey.GetUserID(r.Context())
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
	template, err := c.templateService.FindById(r.Context(), userID, parsedID)
	if err != nil {
		if errors.Is(err, access.ErrPlanRequired) {
			access.StoreError(w, err)
			return
		}
		if errors.Is(err, repository.ErrQuotaExceeded) {
			access.StoreError(w, access.ErrQuotaExceeded)
			return
		}
		if errors.Is(err, service.ErrTemplateNotFound) {
			http.Error(w, "template not found", http.StatusNotFound)
			return
		}
		http.Error(w, "operation failed", http.StatusInternalServerError)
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
		if errors.Is(err, access.ErrPlanRequired) {
			access.StoreError(w, err)
			return
		}
		if errors.Is(err, repository.ErrQuotaExceeded) {
			access.StoreError(w, access.ErrQuotaExceeded)
			return
		}
		http.Error(w, "operation failed", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(templates)
}

func (c *TemplateController) DeleteTemplate(w http.ResponseWriter, r *http.Request) {
	user, ok := ctxkey.GetUserID(r.Context())
	if !ok {
		access.Error(w, 401, "unauthorized")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		access.Error(w, 400, "invalid_id")
		return
	}
	if err = c.templateService.Delete(r.Context(), user, id); err != nil {
		if errors.Is(err, access.ErrPlanRequired) {
			access.StoreError(w, err)
			return
		}
		if errors.Is(err, repository.ErrQuotaExceeded) {
			access.StoreError(w, access.ErrQuotaExceeded)
			return
		}
		if errors.Is(err, service.ErrTemplateNotFound) {
			access.Error(w, 404, "template_not_found")
		} else {
			access.StoreError(w, err)
		}
		return
	}
	w.WriteHeader(204)
}
