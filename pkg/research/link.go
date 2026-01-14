package research

import (
	"context"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/services"
	"github.com/docforge/research/src/storage"
)

// LinkInput contains input for creating a link.
type LinkInput struct {
	// ArtifactID is the ID of the artifact to link.
	ArtifactID string

	// DocumentID is the ID of the document being linked to.
	DocumentID string

	// DocumentSection is an optional section reference within the document.
	DocumentSection string

	// LinkType specifies the relationship (supports, contradicts, related).
	LinkType models.LinkType

	// Notes are optional notes about the link.
	Notes string
}

// LinkToDocument creates a link between an artifact and a document.
func (c *Client) LinkToDocument(ctx context.Context, input LinkInput) (*models.DocumentLink, error) {
	linkStore := storage.NewFileLinkStore(c.paths)
	artifactStore := storage.NewFileArtifactStore(c.paths)
	svc := services.NewLinkService(linkStore, artifactStore, c.logger.Logger)

	opts := services.LinkOptions{
		ArtifactID:      input.ArtifactID,
		DocumentID:      input.DocumentID,
		DocumentSection: input.DocumentSection,
		LinkType:        input.LinkType,
		Notes:           input.Notes,
	}

	return svc.LinkToDocument(ctx, opts)
}

// UnlinkFromDocument removes a link.
func (c *Client) UnlinkFromDocument(ctx context.Context, linkID string) error {
	linkStore := storage.NewFileLinkStore(c.paths)
	artifactStore := storage.NewFileArtifactStore(c.paths)
	svc := services.NewLinkService(linkStore, artifactStore, c.logger.Logger)

	return svc.UnlinkFromDocument(ctx, linkID)
}

// GetArtifactLinks returns all links for an artifact.
func (c *Client) GetArtifactLinks(ctx context.Context, artifactID string) ([]*models.DocumentLink, error) {
	linkStore := storage.NewFileLinkStore(c.paths)
	artifactStore := storage.NewFileArtifactStore(c.paths)
	svc := services.NewLinkService(linkStore, artifactStore, c.logger.Logger)

	return svc.GetArtifactLinks(ctx, artifactID)
}

// GetDocumentLinks returns all links for a document.
func (c *Client) GetDocumentLinks(ctx context.Context, documentID string) ([]*models.DocumentLink, error) {
	linkStore := storage.NewFileLinkStore(c.paths)
	artifactStore := storage.NewFileArtifactStore(c.paths)
	svc := services.NewLinkService(linkStore, artifactStore, c.logger.Logger)

	return svc.GetDocumentLinks(ctx, documentID)
}

// GetLink retrieves a single link by ID.
func (c *Client) GetLink(ctx context.Context, linkID string) (*models.DocumentLink, error) {
	linkStore := storage.NewFileLinkStore(c.paths)
	artifactStore := storage.NewFileArtifactStore(c.paths)
	svc := services.NewLinkService(linkStore, artifactStore, c.logger.Logger)

	return svc.GetLink(ctx, linkID)
}

// AcknowledgeDrift marks a link as having acknowledged drift.
func (c *Client) AcknowledgeDrift(ctx context.Context, linkID string) (*models.DocumentLink, error) {
	linkStore := storage.NewFileLinkStore(c.paths)
	artifactStore := storage.NewFileArtifactStore(c.paths)
	svc := services.NewLinkService(linkStore, artifactStore, c.logger.Logger)

	return svc.AcknowledgeDrift(ctx, linkID)
}
