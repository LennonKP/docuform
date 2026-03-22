package provider

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"

	appProvider "github.com/lennonkp/api-docuform/internal/application/provider"
)

// GotenbergProvider implements PDFProvider using Gotenberg service
type GotenbergProvider struct {
	baseURL string
	client  *http.Client
}

// NewGotenbergProvider creates a new Gotenberg-based PDF provider
func NewGotenbergProvider(baseURL string) *GotenbergProvider {
	return &GotenbergProvider{
		baseURL: baseURL,
		client:  &http.Client{},
	}
}

// Name returns the provider name
func (p *GotenbergProvider) Name() string {
	return "gotenberg"
}

// GeneratePDF converts HTML to PDF using Gotenberg service
func (p *GotenbergProvider) GeneratePDF(html string) ([]byte, error) {
	// Create multipart form
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// Add HTML file
	part, err := writer.CreateFormFile("files", "index.html")
	if err != nil {
		return nil, fmt.Errorf("gotenberg: failed to create form file: %w", err)
	}
	_, err = part.Write([]byte(html))
	if err != nil {
		return nil, fmt.Errorf("gotenberg: failed to write HTML: %w", err)
	}

	// Close writer to finalize the form
	err = writer.Close()
	if err != nil {
		return nil, fmt.Errorf("gotenberg: failed to close writer: %w", err)
	}

	// Create request to Gotenberg
	url := fmt.Sprintf("%s/forms/chromium/convert/html", p.baseURL)
	req, err := http.NewRequest("POST", url, &buf)
	if err != nil {
		return nil, fmt.Errorf("gotenberg: failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Send request
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gotenberg: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("gotenberg: unexpected status %d: %s", resp.StatusCode, string(body))
	}

	// Read PDF response
	pdfBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("gotenberg: failed to read response: %w", err)
	}

	return pdfBytes, nil
}

// Ensure GotenbergProvider implements PDFProvider
var _ appProvider.PDFProvider = (*GotenbergProvider)(nil)
