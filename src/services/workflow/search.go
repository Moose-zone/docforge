package workflow

import (
	"context"
	"fmt"
	"math"
	"time"
)

// WebSearcher performs web searches and returns results.
type WebSearcher interface {
	// Search performs a web search and returns results.
	Search(ctx context.Context, query string) (*SearchResults, error)
}

// SearchResults contains the results of a web search.
type SearchResults struct {
	Query   string         `json:"query"`
	Results []SearchResult `json:"results"`
}

// SearchResult represents a single search result.
type SearchResult struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Snippet string `json:"snippet"`
}

// RetryConfig configures retry behavior with exponential backoff (FR-018).
type RetryConfig struct {
	MaxAttempts int           // Maximum number of retry attempts
	BaseDelay   time.Duration // Base delay between retries
	MaxDelay    time.Duration // Maximum delay between retries
}

// DefaultRetryConfig returns the default retry configuration.
func DefaultRetryConfig() *RetryConfig {
	return &RetryConfig{
		MaxAttempts: 3,
		BaseDelay:   time.Second,
		MaxDelay:    30 * time.Second,
	}
}

// RetryableSearcher wraps a WebSearcher with retry logic.
type RetryableSearcher struct {
	searcher WebSearcher
	config   *RetryConfig
}

// NewRetryableSearcher creates a new retryable searcher.
func NewRetryableSearcher(searcher WebSearcher, config *RetryConfig) *RetryableSearcher {
	if config == nil {
		config = DefaultRetryConfig()
	}
	return &RetryableSearcher{
		searcher: searcher,
		config:   config,
	}
}

// Search performs a web search with retry logic.
func (r *RetryableSearcher) Search(ctx context.Context, query string) (*SearchResults, error) {
	var lastErr error

	for attempt := 0; attempt < r.config.MaxAttempts; attempt++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		results, err := r.searcher.Search(ctx, query)
		if err == nil {
			return results, nil
		}

		lastErr = err

		// Calculate exponential backoff delay
		delay := time.Duration(float64(r.config.BaseDelay) * math.Pow(2, float64(attempt)))
		if delay > r.config.MaxDelay {
			delay = r.config.MaxDelay
		}

		// Wait before retrying
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}
	}

	return nil, fmt.Errorf("search failed after %d attempts: %w", r.config.MaxAttempts, lastErr)
}

// MockWebSearcher is a mock implementation for testing.
type MockWebSearcher struct {
	Results map[string]*SearchResults
}

// NewMockWebSearcher creates a mock web searcher.
func NewMockWebSearcher() *MockWebSearcher {
	return &MockWebSearcher{
		Results: make(map[string]*SearchResults),
	}
}

// Search returns mock results.
func (m *MockWebSearcher) Search(ctx context.Context, query string) (*SearchResults, error) {
	if results, ok := m.Results[query]; ok {
		return results, nil
	}

	// Return empty results by default
	return &SearchResults{
		Query:   query,
		Results: []SearchResult{},
	}, nil
}

// AddResult adds a mock result for a query.
func (m *MockWebSearcher) AddResult(query string, results *SearchResults) {
	m.Results[query] = results
}
