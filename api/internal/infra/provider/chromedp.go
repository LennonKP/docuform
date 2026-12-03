package provider

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"net/url"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	appProvider "github.com/lennonkp/api-docuform/internal/application/provider"
)

type ChromeDPProvider struct {
	timeout time.Duration
}

func NewChromeDPProvider() *ChromeDPProvider {
	return &ChromeDPProvider{
		timeout: 30 * time.Second,
	}
}

func (p *ChromeDPProvider) Name() string {
	return "chromedp"
}

func (p *ChromeDPProvider) GeneratePDF(parent context.Context, html string) ([]byte, error) {
	ctx, cancel := chromedp.NewContext(parent)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, p.timeout)
	defer cancel()

	var pdfBuf []byte

	dataURL := "data:text/html;charset=utf-8," + url.PathEscape(html)

	err := chromedp.Run(ctx,
		chromedp.Navigate(dataURL),
		chromedp.WaitReady("body"),
		chromedp.ActionFunc(func(ctx context.Context) error {
			buf, _, err := page.PrintToPDF().
				WithPrintBackground(true).
				WithMarginTop(0.4).
				WithMarginBottom(0.4).
				WithMarginLeft(0.4).
				WithMarginRight(0.4).
				WithPaperWidth(8.27).   // A4 width in inches
				WithPaperHeight(11.69). // A4 height in inches
				Do(ctx)
			if err != nil {
				return err
			}
			pdfBuf = buf
			return nil
		}),
	)

	if err != nil {
		return nil, fmt.Errorf("chromedp PDF generation failed: %w", err)
	}

	return pdfBuf, nil
}

// Ensure ChromeDPProvider implements PDFProvider
var _ appProvider.PDFProvider = (*ChromeDPProvider)(nil)

// HTMLWrapper wraps content with proper HTML structure for PDF rendering
func HTMLWrapper(title, content string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
	<meta charset="UTF-8">
	<title>%s</title>
	<link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&family=Outfit:wght@500;700&display=swap" rel="stylesheet">
	<style>
		body {
			font-family: 'Inter', sans-serif;
			max-width: 100%%;
			margin: 0;
			padding: 40px;
			line-height: 1.6;
			font-size: 12pt;
			color: #000;
		}
		h1, h2, h3, h4, h5, h6 {
			font-family: 'Outfit', sans-serif;
		}
		h1 { 
			text-align: center; 
			margin-bottom: 32px;
			font-size: 18pt;
		}
		h2 { 
			margin-top: 24px; 
			font-size: 14pt;
		}
		p { 
			margin: 16px 0; 
			text-align: justify;
		}
	</style>
</head>
<body>
	%s
</body>
</html>`, html.EscapeString(title), content)
}

// BufferToReader converts a byte slice to a bytes.Reader
func BufferToReader(buf []byte) *bytes.Reader {
	return bytes.NewReader(buf)
}
