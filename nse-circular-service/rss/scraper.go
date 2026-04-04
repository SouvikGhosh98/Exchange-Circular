package rss

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/ledongthuc/pdf"
)

var httpClient = &http.Client{
	Timeout: 60 * time.Second,
	Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // Helps with some NSE cert issues
		ForceAttemptHTTP2: false,                               // Force HTTP/1.1 to avoid http2ErrCodeInternal
	},
}

const userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

// FetchFullContent specifically fetches and extracts text from a PDF URL
func FetchFullContent(ctx context.Context, url string) (string, error) {
	// 1. Ignore ZIP files as requested
	if strings.HasSuffix(strings.ToLower(url), ".zip") {
		return "", nil // Informative but silent skip
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", err
	}

	// Add user-agent to look like a browser
	req.Header.Set("User-Agent", userAgent)
	
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to fetch PDF from %s: status %d", url, resp.StatusCode)
	}

	return readPDF(resp.Body)
}

func readPDF(r io.Reader) (string, error) {
	tempFile, err := os.CreateTemp("", "nse-circular-*.pdf")
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	size, err := io.Copy(tempFile, r)
	if err != nil {
		return "", fmt.Errorf("failed to save PDF to temp file: %w", err)
	}

	res, err := pdf.NewReader(tempFile, size)
	if err != nil {
		return "", fmt.Errorf("failed to parse PDF: %w", err)
	}

	var buf strings.Builder
	b, err := res.GetPlainText()
	if err != nil || b == nil {
		for i := 1; i <= res.NumPage(); i++ {
			p := res.Page(i)
			if p.V.IsNull() {
				continue
			}
			s, _ := p.GetPlainText(nil)
			buf.WriteString(s)
		}
	} else {
		_, _ = io.Copy(&buf, b)
	}

	return strings.TrimSpace(buf.String()), nil
}
