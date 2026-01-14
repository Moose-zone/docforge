package research

import (
	"context"
	"time"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/search"
	"github.com/docforge/research/src/services"
	"github.com/docforge/research/src/storage"
)

// CreateArtifactInput contains the input for creating an artifact.
type CreateArtifactInput struct {
	// Title is the human-readable title for the artifact (required).
	Title string

	// Content is optional pre-fetched content. If empty, content will be fetched from source.
	Content string

	// SourceType specifies the type of source (web, document, interview, observation).
	SourceType models.SourceType

	// URL is the web URL for web sources.
	URL string

	// FilePath is the local file path for document sources.
	FilePath string

	// Confidence is the user-assigned confidence level (high, medium, low).
	// Defaults to "medium" if not specified.
	Confidence models.ConfidenceLevel

	// Tags are optional categorization tags.
	Tags []string
}

// CreateArtifact creates a new research artifact.
func (c *Client) CreateArtifact(ctx context.Context, input CreateArtifactInput) (*models.Artifact, error) {
	store := storage.NewFileArtifactStore(c.paths)
	svc := services.NewArtifactService(store, c.logger.Logger)

	source := models.SourceReference{
		SourceType:   input.SourceType,
		URL:          input.URL,
		FilePath:     input.FilePath,
		AccessDate:   time.Now(),
		Availability: models.AvailabilityUnknown,
	}

	opts := services.CreateOptions{
		Title:      input.Title,
		Content:    input.Content,
		Source:     source,
		Confidence: input.Confidence,
		Tags:       input.Tags,
	}

	artifact, err := svc.Create(ctx, opts)
	if err != nil {
		return nil, err
	}

	// Index the artifact for search
	if err := c.indexArtifact(ctx, artifact); err != nil {
		c.logger.WarnContext(ctx, "failed to index artifact", "id", artifact.ID, "error", err)
	}

	return artifact, nil
}

// indexArtifact indexes an artifact for search.
func (c *Client) indexArtifact(ctx context.Context, artifact *models.Artifact) error {
	index, err := search.OpenIndex(c.paths.IndexPath())
	if err != nil {
		return err
	}
	defer index.Close()

	indexer := search.NewIndexer(index)
	return indexer.Index(ctx, artifact)
}

// GetArtifact retrieves an artifact by ID.
func (c *Client) GetArtifact(ctx context.Context, id string) (*models.Artifact, error) {
	store := storage.NewFileArtifactStore(c.paths)
	svc := services.NewArtifactService(store, c.logger.Logger)

	return svc.Get(ctx, id)
}

// RetryFetch attempts to fetch content for a pending artifact.
func (c *Client) RetryFetch(ctx context.Context, id string) (*models.Artifact, error) {
	store := storage.NewFileArtifactStore(c.paths)
	svc := services.NewArtifactService(store, c.logger.Logger)

	artifact, err := svc.RetryFetch(ctx, id)
	if err != nil {
		return artifact, err
	}

	// Reindex the artifact if content was fetched
	if artifact.ContentStatus == models.ContentStatusComplete {
		if err := c.indexArtifact(ctx, artifact); err != nil {
			c.logger.WarnContext(ctx, "failed to reindex artifact", "id", artifact.ID, "error", err)
		}
	}

	return artifact, nil
}

// ListArtifacts returns all artifact IDs.
func (c *Client) ListArtifacts(ctx context.Context) ([]string, error) {
	store := storage.NewFileArtifactStore(c.paths)
	svc := services.NewArtifactService(store, c.logger.Logger)

	return svc.List(ctx)
}
