package provider

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"

	appProvider "github.com/lennonkp/api-docuform/internal/application/provider"
)

const (
	maxHTMLBytes = 10 << 20
	maxPDFBytes  = 50 << 20
)

// GotenbergProvider implements PDFProvider using the Gotenberg service.
type GotenbergProvider struct {
	baseURL  string
	audience string
	client   *http.Client
}

func NewGotenbergProvider(baseURL, audience string) *GotenbergProvider {
	return &GotenbergProvider{
		baseURL:  strings.TrimRight(baseURL, "/"),
		audience: audience,
		client:   &http.Client{Timeout: 110 * time.Second},
	}
}

func (p *GotenbergProvider) Name() string {
	return "gotenberg"
}

func (p *GotenbergProvider) GeneratePDF(ctx context.Context, html string) ([]byte, error) {
	if len(html) > maxHTMLBytes {
		return nil, fmt.Errorf("gotenberg: HTML exceeds %d bytes", maxHTMLBytes)
	}

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("files", "index.html")
	if err != nil {
		return nil, fmt.Errorf("gotenberg: failed to create form file: %w", err)
	}
	if _, err := io.WriteString(part, html); err != nil {
		return nil, fmt.Errorf("gotenberg: failed to write HTML: %w", err)
	}
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("gotenberg: failed to close multipart form: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/forms/chromium/convert/html", &buf)
	if err != nil {
		return nil, fmt.Errorf("gotenberg: failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if p.audience != "" {
		token, err := p.cloudRunIDToken(ctx)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gotenberg: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<10))
		return nil, fmt.Errorf("gotenberg: unexpected status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	pdfBytes, err := io.ReadAll(io.LimitReader(resp.Body, maxPDFBytes+1))
	if err != nil {
		return nil, fmt.Errorf("gotenberg: failed to read PDF: %w", err)
	}
	if len(pdfBytes) > maxPDFBytes {
		return nil, fmt.Errorf("gotenberg: PDF exceeds %d bytes", maxPDFBytes)
	}
	return pdfBytes, nil
}

func (p *GotenbergProvider) cloudRunIDToken(ctx context.Context) (string, error) {
	metadataURL := "http://metadata.google.internal/computeMetadata/v1/instance/service-accounts/default/identity?audience=" + url.QueryEscape(p.audience) + "&format=full"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, metadataURL, nil)
	if err != nil {
		return "", fmt.Errorf("gotenberg: failed to create identity-token request: %w", err)
	}
	req.Header.Set("Metadata-Flavor", "Google")
	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("gotenberg: failed to obtain Cloud Run identity token: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		return "", fmt.Errorf("gotenberg: identity-token endpoint returned %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	token, err := io.ReadAll(io.LimitReader(resp.Body, 16<<10))
	if err != nil {
		return "", fmt.Errorf("gotenberg: failed to read Cloud Run identity token: %w", err)
	}
	if len(token) == 0 || len(token) >= 16<<10 {
		return "", fmt.Errorf("gotenberg: Cloud Run identity token response was invalid")
	}
	return string(token), nil
}

var _ appProvider.PDFProvider = (*GotenbergProvider)(nil)
