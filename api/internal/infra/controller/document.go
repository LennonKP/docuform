package controller

import (
	"encoding/json"
	"fmt"
	"net/http"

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
	c.generatePDF(w, r, c.pdfProvider)
}

func (c *DocumentController) generatePDF(w http.ResponseWriter, r *http.Request, pdfProvider provider.PDFProvider) {
	var dto dto.GenerateDocumentDto
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		http.Error(w, fmt.Sprintf("invalid request body: %s", err.Error()), http.StatusBadRequest)
		return
	}

	if dto.HTML == "" {
		http.Error(w, "html is required", http.StatusBadRequest)
		return
	}

	// Wrap HTML with proper document structure
	fullHTML := infraProvider.HTMLWrapper(dto.Title, dto.HTML)

	// Generate PDF
	pdfBytes, err := pdfProvider.GeneratePDF(fullHTML)
	if err != nil {
		http.Error(w, fmt.Sprintf("PDF generation failed (%s): %s", pdfProvider.Name(), err.Error()), http.StatusInternalServerError)
		return
	}

	// Set headers for PDF download
	filename := "documento.pdf"
	if dto.Title != "" {
		filename = dto.Title + ".pdf"
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(pdfBytes)))
	w.Header().Set("X-PDF-Provider", pdfProvider.Name())

	w.WriteHeader(http.StatusOK)
	w.Write(pdfBytes)
}
