package provider

type PDFProvider interface {
	GeneratePDF(html string) ([]byte, error)
	Name() string
}
