package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/lennonkp/api-docuform/internal/infra/access"
	"github.com/lennonkp/api-docuform/internal/infra/ctxkey"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/lennonkp/api-docuform/internal/application/dto"
	"github.com/lennonkp/api-docuform/internal/application/provider"
	infraProvider "github.com/lennonkp/api-docuform/internal/infra/provider"
)

type DocumentController struct {
	pdfProvider provider.PDFProvider
	usage       *access.Store
}

func NewDocumentController(pdfProvider provider.PDFProvider, stores ...*access.Store) *DocumentController {
	c := &DocumentController{pdfProvider: pdfProvider}
	if len(stores) > 0 {
		c.usage = stores[0]
	}
	return c
}

func (c *DocumentController) GeneratePDF(w http.ResponseWriter, r *http.Request) {
	c.generatePDF(w, r, c.pdfProvider)
}

func (c *DocumentController) generatePDF(w http.ResponseWriter, r *http.Request, pdfProvider provider.PDFProvider) {
	var dto dto.GenerateDocumentDto
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 12<<20)).Decode(&dto); err != nil {
		http.Error(w, fmt.Sprintf("invalid request body: %s", err.Error()), http.StatusBadRequest)
		return
	}

	if dto.HTML == "" {
		http.Error(w, "html is required", http.StatusBadRequest)
		return
	}

	if os.Getenv("CONVERSIONS_ENABLED") == "false" {
		access.StoreError(w, access.ErrUnavailable)
		return
	}
	dto.HTML = access.SanitizeHTML(dto.HTML)
	if c.usage != nil {
		user, ok := ctxkey.GetUserID(r.Context())
		if !ok {
			access.Error(w, 401, "unauthorized")
			return
		}
		allowed, err := c.usage.Rate(r.Context(), "pdf", user.String(), 5, time.Minute)
		if err != nil {
			access.StoreError(w, err)
			return
		}
		if !allowed {
			w.Header().Set("Retry-After", "60")
			access.Error(w, 429, "rate_limited")
			return
		}
		id, err := c.usage.Reserve(r.Context(), user, "pdf", 1, r.Header.Get("Idempotency-Key"), access.Hash(dto.Title+"\x00"+dto.HTML))
		if err != nil {
			access.StoreError(w, err)
			return
		}
		completed := false
		defer func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := c.usage.Finish(ctx, id, completed); err != nil {
				log.Print("failed to finish PDF reservation")
			}
		}()
		fullHTML := infraProvider.HTMLWrapper(dto.Title, dto.HTML)
		pdfBytes, err := pdfProvider.GeneratePDF(r.Context(), fullHTML)
		if err != nil {
			log.Printf("PDF conversion failed: %v", err)
			access.Error(w, 502, "conversion_failed")
			return
		}
		completed = true
		c.writePDF(w, dto.Title, pdfBytes)
		return
	}
	// Wrap HTML with proper document structure
	fullHTML := infraProvider.HTMLWrapper(dto.Title, dto.HTML)

	// Generate PDF
	pdfBytes, err := pdfProvider.GeneratePDF(r.Context(), fullHTML)
	if err != nil {
		log.Printf("PDF generation failed using %s: %v", pdfProvider.Name(), err)
		http.Error(w, "PDF generation failed; please try again", http.StatusBadGateway)
		return
	}

	c.writePDF(w, dto.Title, pdfBytes)
}

func (c *DocumentController) writePDF(w http.ResponseWriter, title string, pdfBytes []byte) {
	// Set headers for PDF download
	filename := "documento.pdf"
	if title != "" {
		title := strings.ReplaceAll(title, "\\", "/")
		title = filepath.Base(title)
		title = strings.Map(func(r rune) rune {
			if r < 0x20 || r == 0x7f {
				return -1
			}
			return r
		}, title)
		if title != "" && title != "." {
			filename = title + ".pdf"
		}
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filename}))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(pdfBytes)))
	w.Header().Set("X-PDF-Provider", c.pdfProvider.Name())

	w.WriteHeader(http.StatusOK)
	w.Write(pdfBytes)
}
