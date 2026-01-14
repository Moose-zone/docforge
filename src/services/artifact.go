package services

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/storage"
)

var tracer = otel.Tracer("docforge/services")

// ArtifactService handles artifact operations.
type ArtifactService struct {
	store   storage.ArtifactStore
	fetcher *Fetcher
	logger  *slog.Logger
}

// NewArtifactService creates a new artifact service.
func NewArtifactService(store storage.ArtifactStore, logger *slog.Logger) *ArtifactService {
	if logger == nil {
		logger = slog.Default()
	}
	return &ArtifactService{
		store:   store,
		fetcher: NewFetcher(),
		logger:  logger,
	}
}

// CreateOptions contains options for creating an artifact.
type CreateOptions struct {
	Title      string
	Content    string // Optional: if provided, skips fetching
	Source     models.SourceReference
	Confidence models.ConfidenceLevel // Default: medium
	Tags       []string               // Default: empty
}

// Create creates a new research artifact.
func (s *ArtifactService) Create(ctx context.Context, opts CreateOptions) (*models.Artifact, error) {
	ctx, span := tracer.Start(ctx, "ArtifactService.Create",
		trace.WithAttributes(
			attribute.String("title", opts.Title),
			attribute.String("source.type", string(opts.Source.SourceType)),
		))
	defer span.End()

	s.logger.InfoContext(ctx, "creating artifact",
		slog.String("title", opts.Title),
		slog.String("source_type", string(opts.Source.SourceType)),
	)

	// Generate ID
	id, err := models.GenerateArtifactID()
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to generate ID")
		return nil, fmt.Errorf("failed to generate artifact ID: %w", err)
	}

	span.SetAttributes(attribute.String("artifact.id", id))

	// Set defaults
	confidence := opts.Confidence
	if confidence == "" {
		confidence = models.ConfidenceMedium
	}

	tags := opts.Tags
	if tags == nil {
		tags = []string{}
	}

	now := time.Now().UTC()

	// Determine content and status
	var content string
	var contentStatus models.ContentStatus

	if opts.Content != "" {
		// Content provided directly
		content = opts.Content
		contentStatus = models.ContentStatusComplete
	} else {
		// Attempt to fetch content
		result := s.fetcher.Fetch(ctx, opts.Source)
		if result.Error != nil {
			s.logger.WarnContext(ctx, "content fetch failed, creating pending artifact",
				slog.String("artifact_id", id),
				slog.String("error", result.Error.Error()),
			)
			span.AddEvent("fetch_failed", trace.WithAttributes(
				attribute.String("error", result.Error.Error()),
			))
			// Create metadata-only artifact with pending status
			content = ""
			contentStatus = models.ContentStatusPending
			opts.Source.Availability = models.AvailabilityUnavailable
		} else {
			content = result.Content
			contentStatus = models.ContentStatusComplete
			opts.Source.Availability = result.Availability
		}
	}

	artifact := &models.Artifact{
		ID:            id,
		Title:         opts.Title,
		Content:       content,
		ContentStatus: contentStatus,
		SourceRef:     opts.Source,
		RetrievalDate: now,
		Confidence:    confidence,
		Tags:          tags,
		Version:       1,
		CreatedAt:     now,
		ModifiedAt:    now,
	}

	// Validate and save
	if err := artifact.Validate(); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "validation failed")
		return nil, fmt.Errorf("invalid artifact: %w", err)
	}

	if err := s.store.Save(ctx, artifact); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "save failed")
		return nil, fmt.Errorf("failed to save artifact: %w", err)
	}

	s.logger.InfoContext(ctx, "artifact created",
		slog.String("artifact_id", id),
		slog.String("status", string(contentStatus)),
	)

	span.SetStatus(codes.Ok, "artifact created")
	return artifact, nil
}

// Get retrieves an artifact by ID.
func (s *ArtifactService) Get(ctx context.Context, id string) (*models.Artifact, error) {
	ctx, span := tracer.Start(ctx, "ArtifactService.Get",
		trace.WithAttributes(attribute.String("artifact.id", id)))
	defer span.End()

	artifact, err := s.store.Get(ctx, id)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "get failed")
		return nil, err
	}

	// Check for soft delete
	if artifact.ContentStatus == models.ContentStatusDeleted {
		span.SetAttributes(attribute.Bool("artifact.deleted", true))
	}

	span.SetStatus(codes.Ok, "artifact retrieved")
	return artifact, nil
}

// RetryFetch attempts to fetch content for a pending artifact.
func (s *ArtifactService) RetryFetch(ctx context.Context, id string) (*models.Artifact, error) {
	ctx, span := tracer.Start(ctx, "ArtifactService.RetryFetch",
		trace.WithAttributes(attribute.String("artifact.id", id)))
	defer span.End()

	s.logger.InfoContext(ctx, "retrying fetch for artifact",
		slog.String("artifact_id", id),
	)

	// Get existing artifact
	artifact, err := s.store.Get(ctx, id)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "get failed")
		return nil, err
	}

	// Only retry for pending artifacts
	if artifact.ContentStatus != models.ContentStatusPending {
		span.AddEvent("skip_retry", trace.WithAttributes(
			attribute.String("reason", "not pending"),
			attribute.String("status", string(artifact.ContentStatus)),
		))
		return artifact, nil
	}

	// Attempt fetch
	result := s.fetcher.Fetch(ctx, artifact.SourceRef)
	if result.Error != nil {
		span.AddEvent("retry_failed", trace.WithAttributes(
			attribute.String("error", result.Error.Error()),
		))
		s.logger.WarnContext(ctx, "retry fetch failed",
			slog.String("artifact_id", id),
			slog.String("error", result.Error.Error()),
		)
		return artifact, result.Error
	}

	// Update artifact
	artifact.Content = result.Content
	artifact.ContentStatus = models.ContentStatusComplete
	artifact.SourceRef.Availability = result.Availability
	artifact.RetrievalDate = time.Now().UTC()
	artifact.ModifiedAt = time.Now().UTC()

	if err := s.store.Save(ctx, artifact); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "save failed")
		return nil, fmt.Errorf("failed to save artifact: %w", err)
	}

	s.logger.InfoContext(ctx, "artifact fetch retry succeeded",
		slog.String("artifact_id", id),
	)

	span.SetStatus(codes.Ok, "fetch retry succeeded")
	return artifact, nil
}

// List returns all artifact IDs.
func (s *ArtifactService) List(ctx context.Context) ([]string, error) {
	ctx, span := tracer.Start(ctx, "ArtifactService.List")
	defer span.End()

	ids, err := s.store.List(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "list failed")
		return nil, err
	}

	span.SetAttributes(attribute.Int("count", len(ids)))
	span.SetStatus(codes.Ok, "listed artifacts")
	return ids, nil
}

// UpdateOptions contains options for updating an artifact.
type UpdateOptions struct {
	Title        *string
	Content      *string
	Confidence   *models.ConfidenceLevel
	Tags         []string
	ChangeReason string
}

// Update updates an artifact and creates a version snapshot.
func (s *ArtifactService) Update(ctx context.Context, id string, opts UpdateOptions, versionStore storage.VersionStore) (*models.Artifact, error) {
	ctx, span := tracer.Start(ctx, "ArtifactService.Update",
		trace.WithAttributes(attribute.String("artifact.id", id)))
	defer span.End()

	s.logger.InfoContext(ctx, "updating artifact", slog.String("artifact_id", id))

	// Get existing artifact
	artifact, err := s.store.Get(ctx, id)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "get failed")
		return nil, err
	}

	// Check if deleted
	if artifact.ContentStatus == models.ContentStatusDeleted {
		return nil, fmt.Errorf("cannot update deleted artifact: %s", id)
	}

	// Create version snapshot before update
	versionSvc := NewVersionService(versionStore, s.store, s.logger)
	if _, err := versionSvc.CreateSnapshot(ctx, artifact, opts.ChangeReason); err != nil {
		s.logger.WarnContext(ctx, "failed to create version snapshot",
			slog.String("artifact_id", id),
			slog.String("error", err.Error()),
		)
	}

	// Apply updates
	if opts.Title != nil {
		artifact.Title = *opts.Title
	}
	if opts.Content != nil {
		artifact.Content = *opts.Content
	}
	if opts.Confidence != nil {
		artifact.Confidence = *opts.Confidence
	}
	if opts.Tags != nil {
		artifact.Tags = opts.Tags
	}

	// Increment version and update timestamp
	artifact.Version++
	artifact.ModifiedAt = time.Now().UTC()

	// Save updated artifact
	if err := s.store.Save(ctx, artifact); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "save failed")
		return nil, fmt.Errorf("failed to save artifact: %w", err)
	}

	s.logger.InfoContext(ctx, "artifact updated",
		slog.String("artifact_id", id),
		slog.Int("version", artifact.Version),
	)

	span.SetStatus(codes.Ok, "artifact updated")
	return artifact, nil
}

// Delete soft-deletes an artifact.
func (s *ArtifactService) Delete(ctx context.Context, id string) (*models.Artifact, error) {
	ctx, span := tracer.Start(ctx, "ArtifactService.Delete",
		trace.WithAttributes(attribute.String("artifact.id", id)))
	defer span.End()

	s.logger.InfoContext(ctx, "deleting artifact", slog.String("artifact_id", id))

	// Get existing artifact
	artifact, err := s.store.Get(ctx, id)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "get failed")
		return nil, err
	}

	// Already deleted?
	if artifact.ContentStatus == models.ContentStatusDeleted {
		return artifact, nil
	}

	// Soft delete
	now := time.Now().UTC()
	artifact.ContentStatus = models.ContentStatusDeleted
	artifact.DeletedAt = &now
	artifact.ModifiedAt = now

	// Save
	if err := s.store.Save(ctx, artifact); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "save failed")
		return nil, fmt.Errorf("failed to save artifact: %w", err)
	}

	s.logger.InfoContext(ctx, "artifact deleted",
		slog.String("artifact_id", id),
	)

	span.SetStatus(codes.Ok, "artifact deleted")
	return artifact, nil
}
