package research

import (
	"context"
	"time"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/search"
	"github.com/docforge/research/src/services"
	"github.com/docforge/research/src/storage"
)

// SearchInput contains search parameters.
type SearchInput struct {
	// Query is the full-text search query.
	Query string

	// Tags filters by tags (AND logic).
	Tags []string

	// Confidence filters by confidence level.
	Confidence models.ConfidenceLevel

	// SourceType filters by source type.
	SourceType models.SourceType

	// FromDate filters by created date (from).
	FromDate *time.Time

	// ToDate filters by created date (to).
	ToDate *time.Time

	// SortBy specifies the sort field: relevance, date, title.
	SortBy string

	// SortDesc sorts in descending order.
	SortDesc bool

	// Limit is the maximum number of results (default 20, max 100).
	Limit int

	// Offset is the pagination offset.
	Offset int

	// QualityMin filters by minimum quality score (0.0-1.0).
	QualityMin *float64

	// QualityMax filters by maximum quality score (0.0-1.0).
	QualityMax *float64

	// IncludeUnassessed includes artifacts without quality scores in results.
	IncludeUnassessed bool
}

// SearchOutput contains search results.
type SearchOutput struct {
	// Artifacts contains the matching artifacts.
	Artifacts []*models.Artifact `json:"artifacts"`

	// Total is the total number of matching artifacts.
	Total uint64 `json:"total"`

	// Took is the time taken for the search.
	Took time.Duration `json:"took"`

	// Suggestions contains search suggestions if no results.
	Suggestions []string `json:"suggestions,omitempty"`
}

// Search searches for artifacts matching the given criteria.
func (c *Client) Search(ctx context.Context, input SearchInput) (*SearchOutput, error) {
	index, err := search.OpenIndex(c.paths.IndexPath())
	if err != nil {
		return nil, err
	}
	defer index.Close()

	store := storage.NewFileArtifactStore(c.paths)
	svc := services.NewSearchService(index, store, c.logger.Logger)

	opts := services.SearchOptions{
		Query:             input.Query,
		Tags:              input.Tags,
		Confidence:        input.Confidence,
		SourceType:        input.SourceType,
		FromDate:          input.FromDate,
		ToDate:            input.ToDate,
		SortBy:            input.SortBy,
		SortDesc:          input.SortDesc,
		Limit:             input.Limit,
		Offset:            input.Offset,
		QualityMin:        input.QualityMin,
		QualityMax:        input.QualityMax,
		IncludeUnassessed: input.IncludeUnassessed,
	}

	result, err := svc.Search(ctx, opts)
	if err != nil {
		return nil, err
	}

	return &SearchOutput{
		Artifacts:   result.Artifacts,
		Total:       result.Total,
		Took:        result.Took,
		Suggestions: result.Suggestions,
	}, nil
}

// IndexArtifact indexes an artifact for search.
func (c *Client) IndexArtifact(ctx context.Context, artifact *models.Artifact) error {
	index, err := search.OpenIndex(c.paths.IndexPath())
	if err != nil {
		return err
	}
	defer index.Close()

	indexer := search.NewIndexer(index)
	return indexer.Index(ctx, artifact)
}
