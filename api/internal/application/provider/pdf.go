package provider

import "context"

type PDFProvider interface {
	GeneratePDF(ctx context.Context, html string) ([]byte, error)
	Name() string
}
