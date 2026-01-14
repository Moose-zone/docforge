package services

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/storage"
)

// LinkService handles document-artifact linking operations.
type LinkService struct {
	linkStore     storage.LinkStore
	artifactStore storage.ArtifactStore
	logger        *slog.Logger
}

// NewLinkService creates a new link service.
func NewLinkService(linkStore storage.LinkStore, artifactStore storage.ArtifactStore, logger *slog.Logger) *LinkService {
	if logger == nil {
		logger = slog.Default()
	}
	return &LinkService{
		linkStore:     linkStore,
		artifactStore: artifactStore,
		logger:        logger,
	}
}

// LinkOptions contains options for creating a link.
type LinkOptions struct {
	ArtifactID      string
	DocumentID      string
	DocumentSection string
	LinkType        models.LinkType
	Notes           string
}

// LinkToDocument creates a link between an artifact and a document section.
func (s *LinkService) LinkToDocument(ctx context.Context, opts LinkOptions) (*models.DocumentLink, error) {
	ctx, span := tracer.Start(ctx, "LinkService.LinkToDocument",
		trace.WithAttributes(
			attribute.String("artifact.id", opts.ArtifactID),
			attribute.String("document.id", opts.DocumentID),
		))
	defer span.End()

	s.logger.InfoContext(ctx, "creating link",
		slog.String("artifact_id", opts.ArtifactID),
		slog.String("document_id", opts.DocumentID),
	)

	// Verify artifact exists
	artifact, err := s.artifactStore.Get(ctx, opts.ArtifactID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "artifact not found")
		return nil, fmt.Errorf("artifact not found: %w", err)
	}

	// Generate link ID
	id, err := models.GenerateLinkID()
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to generate ID")
		return nil, fmt.Errorf("failed to generate link ID: %w", err)
	}

	// Set default link type
	linkType := opts.LinkType
	if linkType == "" {
		linkType = models.LinkTypeSupports
	}

	now := time.Now().UTC()

	link := &models.DocumentLink{
		ID:              id,
		ArtifactID:      opts.ArtifactID,
		DocumentID:      opts.DocumentID,
		DocumentSection: opts.DocumentSection,
		LinkType:        linkType,
		ArtifactVersion: artifact.Version,
		LinkedAt:        now,
		Notes:           opts.Notes,
	}

	// Check if artifact is deleted
	if artifact.ContentStatus == models.ContentStatusDeleted {
		link.SourceDeleted = true
	}

	if err := s.linkStore.SaveLink(ctx, link); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "save failed")
		return nil, fmt.Errorf("failed to save link: %w", err)
	}

	s.logger.InfoContext(ctx, "link created",
		slog.String("link_id", id),
		slog.String("artifact_id", opts.ArtifactID),
		slog.String("document_id", opts.DocumentID),
	)

	span.SetStatus(codes.Ok, "link created")
	return link, nil
}

// UnlinkFromDocument removes a link between an artifact and a document.
func (s *LinkService) UnlinkFromDocument(ctx context.Context, linkID string) error {
	ctx, span := tracer.Start(ctx, "LinkService.UnlinkFromDocument",
		trace.WithAttributes(attribute.String("link.id", linkID)))
	defer span.End()

	s.logger.InfoContext(ctx, "removing link", slog.String("link_id", linkID))

	if err := s.linkStore.DeleteLink(ctx, linkID); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "delete failed")
		return fmt.Errorf("failed to delete link: %w", err)
	}

	s.logger.InfoContext(ctx, "link removed", slog.String("link_id", linkID))

	span.SetStatus(codes.Ok, "link removed")
	return nil
}

// GetArtifactLinks returns all links for an artifact.
func (s *LinkService) GetArtifactLinks(ctx context.Context, artifactID string) ([]*models.DocumentLink, error) {
	ctx, span := tracer.Start(ctx, "LinkService.GetArtifactLinks",
		trace.WithAttributes(attribute.String("artifact.id", artifactID)))
	defer span.End()

	links, err := s.linkStore.FindByArtifact(ctx, artifactID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "find failed")
		return nil, err
	}

	// Update drift status for each link
	artifact, _ := s.artifactStore.Get(ctx, artifactID)
	if artifact != nil {
		for _, link := range links {
			s.updateLinkStatus(link, artifact)
		}
	}

	span.SetAttributes(attribute.Int("links.count", len(links)))
	span.SetStatus(codes.Ok, "links retrieved")
	return links, nil
}

// GetDocumentLinks returns all links for a document.
func (s *LinkService) GetDocumentLinks(ctx context.Context, documentID string) ([]*models.DocumentLink, error) {
	ctx, span := tracer.Start(ctx, "LinkService.GetDocumentLinks",
		trace.WithAttributes(attribute.String("document.id", documentID)))
	defer span.End()

	links, err := s.linkStore.FindByDocument(ctx, documentID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "find failed")
		return nil, err
	}

	// Update drift and deleted status for each link
	for _, link := range links {
		artifact, _ := s.artifactStore.Get(ctx, link.ArtifactID)
		if artifact != nil {
			s.updateLinkStatus(link, artifact)
		}
	}

	span.SetAttributes(attribute.Int("links.count", len(links)))
	span.SetStatus(codes.Ok, "links retrieved")
	return links, nil
}

// GetLink retrieves a single link by ID.
func (s *LinkService) GetLink(ctx context.Context, linkID string) (*models.DocumentLink, error) {
	ctx, span := tracer.Start(ctx, "LinkService.GetLink",
		trace.WithAttributes(attribute.String("link.id", linkID)))
	defer span.End()

	link, err := s.linkStore.GetLink(ctx, linkID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "get failed")
		return nil, err
	}

	// Update status
	artifact, _ := s.artifactStore.Get(ctx, link.ArtifactID)
	if artifact != nil {
		s.updateLinkStatus(link, artifact)
	}

	span.SetStatus(codes.Ok, "link retrieved")
	return link, nil
}

// updateLinkStatus updates drift and deleted flags based on current artifact state.
func (s *LinkService) updateLinkStatus(link *models.DocumentLink, artifact *models.Artifact) {
	// Check if source is deleted
	link.SourceDeleted = artifact.ContentStatus == models.ContentStatusDeleted

	// Check for drift (artifact version changed since linking)
	link.HasDrift = artifact.Version > link.ArtifactVersion
}

// FlagDriftForArtifact marks all links for an artifact as having drift.
func (s *LinkService) FlagDriftForArtifact(ctx context.Context, artifactID string, newVersion int) error {
	ctx, span := tracer.Start(ctx, "LinkService.FlagDriftForArtifact",
		trace.WithAttributes(
			attribute.String("artifact.id", artifactID),
			attribute.Int("new_version", newVersion),
		))
	defer span.End()

	links, err := s.linkStore.FindByArtifact(ctx, artifactID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "find failed")
		return err
	}

	for _, link := range links {
		if link.ArtifactVersion < newVersion {
			link.HasDrift = true
			if err := s.linkStore.SaveLink(ctx, link); err != nil {
				s.logger.WarnContext(ctx, "failed to update link drift flag",
					slog.String("link_id", link.ID),
					slog.String("error", err.Error()),
				)
			}
		}
	}

	s.logger.InfoContext(ctx, "flagged drift for artifact links",
		slog.String("artifact_id", artifactID),
		slog.Int("links_count", len(links)),
	)

	span.SetStatus(codes.Ok, "drift flagged")
	return nil
}

// AcknowledgeDrift marks a link as having acknowledged the drift.
func (s *LinkService) AcknowledgeDrift(ctx context.Context, linkID string) (*models.DocumentLink, error) {
	ctx, span := tracer.Start(ctx, "LinkService.AcknowledgeDrift",
		trace.WithAttributes(attribute.String("link.id", linkID)))
	defer span.End()

	link, err := s.linkStore.GetLink(ctx, linkID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "get failed")
		return nil, err
	}

	// Get current artifact version
	artifact, err := s.artifactStore.Get(ctx, link.ArtifactID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "artifact not found")
		return nil, err
	}

	// Update link to current version
	link.ArtifactVersion = artifact.Version
	link.HasDrift = false

	if err := s.linkStore.SaveLink(ctx, link); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "save failed")
		return nil, err
	}

	s.logger.InfoContext(ctx, "drift acknowledged",
		slog.String("link_id", linkID),
		slog.Int("new_version", artifact.Version),
	)

	span.SetStatus(codes.Ok, "drift acknowledged")
	return link, nil
}
