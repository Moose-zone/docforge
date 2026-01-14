package services

import (
	"context"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/storage"
)

// CorpusInfo contains statistics about the research corpus.
type CorpusInfo struct {
	// Counts
	ArtifactCount int `json:"artifactCount"`
	VersionCount  int `json:"versionCount"`
	LinkCount     int `json:"linkCount"`

	// Status breakdown
	CompleteCount int `json:"completeCount"`
	PendingCount  int `json:"pendingCount"`
	DeletedCount  int `json:"deletedCount"`

	// Source type breakdown
	SourceTypeCounts map[string]int `json:"sourceTypeCounts"`

	// Confidence breakdown
	ConfidenceCounts map[string]int `json:"confidenceCounts"`

	// Drift statistics
	LinksWithDrift int `json:"linksWithDrift"`

	// Timestamps
	OldestArtifact *time.Time `json:"oldestArtifact,omitempty"`
	NewestArtifact *time.Time `json:"newestArtifact,omitempty"`

	// Storage
	StoragePath string `json:"storagePath"`
}

// CorpusService handles corpus-level operations.
type CorpusService struct {
	artifactStore storage.ArtifactStore
	versionStore  storage.VersionStore
	linkStore     storage.LinkStore
	storagePath   string
	logger        *slog.Logger
}

// NewCorpusService creates a new corpus service.
func NewCorpusService(
	artifactStore storage.ArtifactStore,
	versionStore storage.VersionStore,
	linkStore storage.LinkStore,
	storagePath string,
	logger *slog.Logger,
) *CorpusService {
	if logger == nil {
		logger = slog.Default()
	}
	return &CorpusService{
		artifactStore: artifactStore,
		versionStore:  versionStore,
		linkStore:     linkStore,
		storagePath:   storagePath,
		logger:        logger,
	}
}

// GetInfo retrieves statistics about the corpus.
func (s *CorpusService) GetInfo(ctx context.Context) (*CorpusInfo, error) {
	ctx, span := tracer.Start(ctx, "CorpusService.GetInfo")
	defer span.End()

	info := &CorpusInfo{
		SourceTypeCounts: make(map[string]int),
		ConfidenceCounts: make(map[string]int),
		StoragePath:      s.storagePath,
	}

	// Get all artifacts
	artifactIDs, err := s.artifactStore.List(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "list artifacts failed")
		return nil, err
	}

	info.ArtifactCount = len(artifactIDs)

	var oldest, newest time.Time

	for _, id := range artifactIDs {
		artifact, err := s.artifactStore.Get(ctx, id)
		if err != nil {
			continue
		}

		// Status counts
		switch artifact.ContentStatus {
		case models.ContentStatusComplete:
			info.CompleteCount++
		case models.ContentStatusPending:
			info.PendingCount++
		case models.ContentStatusDeleted:
			info.DeletedCount++
		}

		// Source type counts
		info.SourceTypeCounts[string(artifact.SourceRef.SourceType)]++

		// Confidence counts
		info.ConfidenceCounts[string(artifact.Confidence)]++

		// Version counts
		versions, _ := s.versionStore.ListVersions(ctx, id)
		info.VersionCount += len(versions)

		// Track oldest/newest
		if oldest.IsZero() || artifact.CreatedAt.Before(oldest) {
			oldest = artifact.CreatedAt
		}
		if newest.IsZero() || artifact.CreatedAt.After(newest) {
			newest = artifact.CreatedAt
		}
	}

	if !oldest.IsZero() {
		info.OldestArtifact = &oldest
	}
	if !newest.IsZero() {
		info.NewestArtifact = &newest
	}

	// Get link counts
	for _, id := range artifactIDs {
		links, err := s.linkStore.FindByArtifact(ctx, id)
		if err != nil {
			continue
		}
		info.LinkCount += len(links)

		// Check for drift
		artifact, _ := s.artifactStore.Get(ctx, id)
		if artifact != nil {
			for _, link := range links {
				if link.ArtifactVersion < artifact.Version {
					info.LinksWithDrift++
				}
			}
		}
	}

	span.SetAttributes(
		attribute.Int("artifacts", info.ArtifactCount),
		attribute.Int("versions", info.VersionCount),
		attribute.Int("links", info.LinkCount),
	)
	span.SetStatus(codes.Ok, "info retrieved")

	return info, nil
}
