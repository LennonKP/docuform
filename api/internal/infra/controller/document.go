package controller

import (
	"encoding/json"
	"errors"
	"log"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"github.com/lennonkp/api-docuform/internal/application/dto"
	"github.com/lennonkp/api-docuform/internal/application/provider"
	infraProvider "github.com/lennonkp/api-docuform/internal/infra/provider"
)

type DocumentController struct {
	pdfProvider provider.PDFProvider
}

func NewDocumentController(pdfProvider provider.PDFProvider) *DocumentController {
	return &DocumentController{
		pdfProvider,
	}
}

func (c *DocumentController) GeneratePDF(w http.ResponseWriter, r *http.Request) {
	const maxDocumentSize = 10 << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxDocumentSize)
	var input dto.GenerateDocumentDto
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "document is too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "invalid document", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(input.HTML) == "" {
		http.Error(w, "html is required", http.StatusBadRequest)
		return
	}

	fullHTML := infraProvider.HTMLWrapper(input.Title, input.HTML)
	pdfBytes, err := c.pdfProvider.GeneratePDF(r.Context(), fullHTML)
	if err != nil {
		log.Printf("PDF generation (%s): %v", c.pdfProvider.Name(), err)
		http.Error(w, "cannot generate PDF", http.StatusBadGateway)
		return
	}

	filename := "documento.pdf"
	if strings.TrimSpace(input.Title) != "" {
		filename = input.Title + ".pdf"
	}
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": filename})
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", disposition)
	w.Header().Set("Content-Length", strconv.Itoa(len(pdfBytes)))
	w.Header().Set("X-PDF-Provider", c.pdfProvider.Name())
	w.Write(pdfBytes)
}
