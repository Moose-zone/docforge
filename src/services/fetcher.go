package services

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/docforge/research/src/models"
)

// FetchResult contains the result of a content fetch operation.
type FetchResult struct {
	Content      string
	Availability models.Availability
	Error        error
}

// Fetcher handles content retrieval from various source types.
type Fetcher struct {
	httpClient *http.Client
}

// NewFetcher creates a new content fetcher.
func NewFetcher() *Fetcher {
	return &Fetcher{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Fetch retrieves content from a source reference.
func (f *Fetcher) Fetch(ctx context.Context, source models.SourceReference) FetchResult {
	switch source.SourceType {
	case models.SourceTypeWeb:
		return f.fetchURL(ctx, source.URL)
	case models.SourceTypeDocument:
		return f.fetchFile(ctx, source.FilePath)
	case models.SourceTypeInterview, models.SourceTypeObservation:
		// These types have no automatic content fetching
		return FetchResult{
			Content:      "",
			Availability: models.AvailabilityUnknown,
			Error:        nil,
		}
	default:
		return FetchResult{
			Error: fmt.Errorf("unsupported source type: %s", source.SourceType),
		}
	}
}

// fetchURL retrieves content from a web URL.
func (f *Fetcher) fetchURL(ctx context.Context, url string) FetchResult {
	if url == "" {
		return FetchResult{
			Error: fmt.Errorf("URL is empty"),
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return FetchResult{
			Availability: models.AvailabilityUnavailable,
			Error:        fmt.Errorf("failed to create request: %w", err),
		}
	}

	resp, err := f.httpClient.Do(req)
	if err != nil {
		return FetchResult{
			Availability: models.AvailabilityUnavailable,
			Error:        fmt.Errorf("failed to fetch URL: %w", err),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return FetchResult{
			Availability: models.AvailabilityUnavailable,
			Error:        fmt.Errorf("HTTP status %d", resp.StatusCode),
		}
	}

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return FetchResult{
			Availability: models.AvailabilityUnavailable,
			Error:        fmt.Errorf("failed to read response body: %w", err),
		}
	}

	return FetchResult{
		Content:      string(content),
		Availability: models.AvailabilityAvailable,
	}
}

// fetchFile retrieves content from a local file.
func (f *Fetcher) fetchFile(ctx context.Context, filePath string) FetchResult {
	if filePath == "" {
		return FetchResult{
			Error: fmt.Errorf("file path is empty"),
		}
	}

	// Check if file exists
	info, err := os.Stat(filePath)
	if os.IsNotExist(err) {
		return FetchResult{
			Availability: models.AvailabilityUnavailable,
			Error:        fmt.Errorf("file does not exist: %s", filePath),
		}
	}
	if err != nil {
		return FetchResult{
			Availability: models.AvailabilityUnknown,
			Error:        fmt.Errorf("failed to stat file: %w", err),
		}
	}

	if info.IsDir() {
		return FetchResult{
			Availability: models.AvailabilityUnavailable,
			Error:        fmt.Errorf("path is a directory, not a file: %s", filePath),
		}
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return FetchResult{
			Availability: models.AvailabilityUnavailable,
			Error:        fmt.Errorf("failed to read file: %w", err),
		}
	}

	return FetchResult{
		Content:      string(content),
		Availability: models.AvailabilityAvailable,
	}
}
