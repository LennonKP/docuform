package provider

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func TestGotenbergProviderConvertsHTML(t *testing.T) {
	provider := NewGotenbergProvider("http://gotenberg.test", "")
	provider.client = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodPost || request.URL.Path != "/forms/chromium/convert/html" {
			t.Errorf("request = %s %s", request.Method, request.URL.Path)
		}
		reader, err := request.MultipartReader()
		if err != nil {
			t.Errorf("MultipartReader() error = %v", err)
			return nil, err
		}
		part, err := reader.NextPart()
		if err != nil {
			t.Errorf("NextPart() error = %v", err)
			return nil, err
		}
		body, err := io.ReadAll(part)
		if err != nil {
			t.Errorf("read HTML file: %v", err)
			return nil, err
		}
		if part.FormName() != "files" || part.FileName() != "index.html" || string(body) != "<html>hello</html>" {
			t.Errorf("uploaded file = %q/%q with body %q", part.FormName(), part.FileName(), body)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader("%PDF-1.7 test")),
			Request:    request,
		}, nil
	})}

	pdf, err := provider.GeneratePDF(context.Background(), "<html>hello</html>")
	if err != nil {
		t.Fatalf("GeneratePDF() error = %v", err)
	}
	if string(pdf) != "%PDF-1.7 test" {
		t.Fatalf("PDF = %q", pdf)
	}
}

func TestGotenbergProviderHonorsRequestCancellation(t *testing.T) {
	started := make(chan struct{})
	provider := NewGotenbergProvider("http://gotenberg.test", "")
	provider.client = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		close(started)
		<-request.Context().Done()
		return nil, request.Context().Err()
	})}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := provider.GeneratePDF(ctx, "<html></html>")
	if err == nil {
		t.Fatal("GeneratePDF() succeeded after request context expired")
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("request did not reach Gotenberg")
	}
}

func TestGotenbergProviderRejectsOversizedHTML(t *testing.T) {
	tooLarge := strings.Repeat("x", maxHTMLBytes+1)
	_, err := NewGotenbergProvider("http://gotenberg.test", "").GeneratePDF(context.Background(), tooLarge)
	if err == nil {
		t.Fatal("GeneratePDF() accepted oversized HTML")
	}
}
