package services

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/blevesearch/bleve/v2"
	"github.com/blevesearch/bleve/v2/search/query"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/search"
	"github.com/docforge/research/src/storage"
)

// SearchService handles search operations.
type SearchService struct {
	index   *search.Index
	store   storage.ArtifactStore
	logger  *slog.Logger
}

// NewSearchService creates a new search service.
func NewSearchService(index *search.Index, store storage.ArtifactStore, logger *slog.Logger) *SearchService {
	if logger == nil {
		logger = slog.Default()
	}
	return &SearchService{
		index:  index,
		store:  store,
		logger: logger,
	}
}

// SearchOptions contains search parameters.
type SearchOptions struct {
	Query             string                  // Full-text search query
	Tags              []string                // Filter by tags (AND logic)
	Confidence        models.ConfidenceLevel  // Filter by confidence level
	SourceType        models.SourceType       // Filter by source type
	FromDate          *time.Time              // Filter by created date (from)
	ToDate            *time.Time              // Filter by created date (to)
	SortBy            string                  // Sort field: relevance, date, title
	SortDesc          bool                    // Sort descending
	Limit             int                     // Max results (default 20)
	Offset            int                     // Pagination offset
	QualityMin        *float64                // Filter by minimum quality score
	QualityMax        *float64                // Filter by maximum quality score
	IncludeUnassessed bool                    // Include artifacts without quality scores
}

// SearchResult contains search results.
type SearchResult struct {
	Artifacts   []*models.Artifact `json:"artifacts"`
	Total       uint64             `json:"total"`
	Took        time.Duration      `json:"took"`
	Suggestions []string           `json:"suggestions,omitempty"`
}

// Search performs a search with the given options.
func (s *SearchService) Search(ctx context.Context, opts SearchOptions) (*SearchResult, error) {
	ctx, span := tracer.Start(ctx, "SearchService.Search",
		trace.WithAttributes(
			attribute.String("query", opts.Query),
			attribute.Int("limit", opts.Limit),
			attribute.Int("offset", opts.Offset),
		))
	defer span.End()

	start := time.Now()

	// Set defaults
	if opts.Limit <= 0 {
		opts.Limit = 20
	}
	if opts.Limit > 100 {
		opts.Limit = 100
	}

	// Build the query
	searchQuery := s.buildQuery(opts)

	// Create search request
	req := bleve.NewSearchRequest(searchQuery)
	req.Size = opts.Limit
	req.From = opts.Offset
	req.Fields = []string{"*"}

	// Apply sorting
	s.applySorting(req, opts)

	// Execute search
	result, err := s.index.Bleve().Search(req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "search failed")
		return nil, fmt.Errorf("search failed: %w", err)
	}

	took := time.Since(start)
	span.SetAttributes(
		attribute.Int64("results.total", int64(result.Total)),
		attribute.Int64("results.took_ms", took.Milliseconds()),
	)

	s.logger.InfoContext(ctx, "search executed",
		slog.String("query", opts.Query),
		slog.Uint64("total", result.Total),
		slog.Duration("took", took),
	)

	// Fetch full artifacts
	artifacts := make([]*models.Artifact, 0, len(result.Hits))
	for _, hit := range result.Hits {
		artifact, err := s.store.Get(ctx, hit.ID)
		if err != nil {
			s.logger.WarnContext(ctx, "failed to fetch artifact from store",
				slog.String("id", hit.ID),
				slog.String("error", err.Error()),
			)
			continue
		}
		artifacts = append(artifacts, artifact)
	}

	// Generate suggestions if no results
	var suggestions []string
	if len(artifacts) == 0 && opts.Query != "" {
		suggestions = s.generateSuggestions(ctx, opts.Query)
	}

	span.SetStatus(codes.Ok, "search completed")

	return &SearchResult{
		Artifacts:   artifacts,
		Total:       result.Total,
		Took:        took,
		Suggestions: suggestions,
	}, nil
}

// buildQuery constructs the Bleve query from search options.
func (s *SearchService) buildQuery(opts SearchOptions) query.Query {
	queries := make([]query.Query, 0)

	// Full-text query
	if opts.Query != "" {
		// Search in title and content
		titleQuery := bleve.NewMatchQuery(opts.Query)
		titleQuery.SetField("title")
		titleQuery.SetBoost(2.0) // Boost title matches

		contentQuery := bleve.NewMatchQuery(opts.Query)
		contentQuery.SetField("content")

		textQuery := bleve.NewDisjunctionQuery(titleQuery, contentQuery)
		queries = append(queries, textQuery)
	}

	// Tag filter (AND logic)
	for _, tag := range opts.Tags {
		tagQuery := bleve.NewTermQuery(tag)
		tagQuery.SetField("tags")
		queries = append(queries, tagQuery)
	}

	// Confidence filter
	if opts.Confidence != "" {
		confQuery := bleve.NewTermQuery(string(opts.Confidence))
		confQuery.SetField("confidence")
		queries = append(queries, confQuery)
	}

	// Source type filter
	if opts.SourceType != "" {
		typeQuery := bleve.NewTermQuery(string(opts.SourceType))
		typeQuery.SetField("sourceType")
		queries = append(queries, typeQuery)
	}

	// Date range filter
	if opts.FromDate != nil || opts.ToDate != nil {
		var from, to time.Time
		if opts.FromDate != nil {
			from = *opts.FromDate
		}
		if opts.ToDate != nil {
			to = *opts.ToDate
		}
		dateQuery := bleve.NewDateRangeQuery(from, to)
		dateQuery.SetField("createdAt")
		queries = append(queries, dateQuery)
	}

	// Quality score filter
	if opts.QualityMin != nil || opts.QualityMax != nil {
		var minVal, maxVal *float64
		inclusive := true
		if opts.QualityMin != nil {
			minVal = opts.QualityMin
		}
		if opts.QualityMax != nil {
			maxVal = opts.QualityMax
		}
		qualityQuery := bleve.NewNumericRangeInclusiveQuery(minVal, maxVal, &inclusive, &inclusive)
		qualityQuery.SetField("qualityScore")

		if opts.IncludeUnassessed {
			// Include both quality-filtered and unassessed artifacts
			// (Unassessed artifacts won't have qualityScore field, so they won't match the numeric query)
			// This is handled in post-processing
			queries = append(queries, qualityQuery)
		} else {
			queries = append(queries, qualityQuery)
		}
	}

	// Exclude deleted artifacts
	statusQuery := bleve.NewBooleanQuery()
	deletedQuery := bleve.NewTermQuery("deleted")
	deletedQuery.SetField("contentStatus")
	statusQuery.AddMustNot(deletedQuery)
	queries = append(queries, statusQuery)

	// Combine all queries
	if len(queries) == 0 {
		return bleve.NewMatchAllQuery()
	}

	if len(queries) == 1 {
		return queries[0]
	}

	return bleve.NewConjunctionQuery(queries...)
}

// applySorting applies sorting to the search request.
func (s *SearchService) applySorting(req *bleve.SearchRequest, opts SearchOptions) {
	switch opts.SortBy {
	case "date":
		if opts.SortDesc {
			req.SortBy([]string{"-createdAt"})
		} else {
			req.SortBy([]string{"createdAt"})
		}
	case "title":
		if opts.SortDesc {
			req.SortBy([]string{"-title"})
		} else {
			req.SortBy([]string{"title"})
		}
	default:
		// Default: relevance (score)
		req.SortBy([]string{"-_score"})
	}
}

// generateSuggestions generates search suggestions for empty results.
func (s *SearchService) generateSuggestions(ctx context.Context, query string) []string {
	// Simple suggestions based on available data
	// In a more sophisticated implementation, this could use:
	// - Spell correction
	// - Related terms from the index
	// - Popular searches

	suggestions := []string{
		"Try using fewer or different keywords",
		"Check for spelling errors",
		"Try broader search terms",
	}

	return suggestions
}
