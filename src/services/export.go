package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/storage"
)

// ExportArchive is the JSON schema for exported research data.
type ExportArchive struct {
	Version     string                    `json:"version"`
	ExportedAt  time.Time                 `json:"exportedAt"`
	Artifacts   []*models.Artifact        `json:"artifacts"`
	Versions    map[string][]*models.ArtifactVersion `json:"versions,omitempty"`
	Links       []*models.DocumentLink    `json:"links,omitempty"`
	Metadata    ExportMetadata            `json:"metadata"`
}

// ExportMetadata contains metadata about the export.
type ExportMetadata struct {
	ArtifactCount int    `json:"artifactCount"`
	VersionCount  int    `json:"versionCount"`
	LinkCount     int    `json:"linkCount"`
	SourceProject string `json:"sourceProject,omitempty"`
}

// ExportService handles export operations.
type ExportService struct {
	artifactStore storage.ArtifactStore
	versionStore  storage.VersionStore
	linkStore     storage.LinkStore
	logger        *slog.Logger
}

// NewExportService creates a new export service.
func NewExportService(
	artifactStore storage.ArtifactStore,
	versionStore storage.VersionStore,
	linkStore storage.LinkStore,
	logger *slog.Logger,
) *ExportService {
	if logger == nil {
		logger = slog.Default()
	}
	return &ExportService{
		artifactStore: artifactStore,
		versionStore:  versionStore,
		linkStore:     linkStore,
		logger:        logger,
	}
}

// ExportOptions contains options for exporting.
type ExportOptions struct {
	// ArtifactIDs specifies which artifacts to export. If empty, exports all.
	ArtifactIDs []string

	// IncludeVersions includes version history in the export.
	IncludeVersions bool

	// IncludeLinks includes document links in the export.
	IncludeLinks bool

	// SourceProject is an optional project name for metadata.
	SourceProject string
}

// Export exports artifacts to an archive.
func (s *ExportService) Export(ctx context.Context, opts ExportOptions) (*ExportArchive, error) {
	ctx, span := tracer.Start(ctx, "ExportService.Export",
		trace.WithAttributes(
			attribute.Bool("include_versions", opts.IncludeVersions),
			attribute.Bool("include_links", opts.IncludeLinks),
		))
	defer span.End()

	s.logger.InfoContext(ctx, "starting export",
		slog.Bool("include_versions", opts.IncludeVersions),
		slog.Bool("include_links", opts.IncludeLinks),
	)

	// Get artifact IDs to export
	artifactIDs := opts.ArtifactIDs
	if len(artifactIDs) == 0 {
		var err error
		artifactIDs, err = s.artifactStore.List(ctx)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, "list artifacts failed")
			return nil, fmt.Errorf("failed to list artifacts: %w", err)
		}
	}

	// Export artifacts
	artifacts := make([]*models.Artifact, 0, len(artifactIDs))
	for _, id := range artifactIDs {
		artifact, err := s.artifactStore.Get(ctx, id)
		if err != nil {
			s.logger.WarnContext(ctx, "failed to get artifact for export",
				slog.String("id", id),
				slog.String("error", err.Error()),
			)
			continue
		}
		artifacts = append(artifacts, artifact)
	}

	archive := &ExportArchive{
		Version:    "1.0",
		ExportedAt: time.Now().UTC(),
		Artifacts:  artifacts,
		Metadata: ExportMetadata{
			ArtifactCount: len(artifacts),
			SourceProject: opts.SourceProject,
		},
	}

	// Export versions if requested
	if opts.IncludeVersions {
		versions := make(map[string][]*models.ArtifactVersion)
		totalVersions := 0
		for _, artifact := range artifacts {
			artifactVersions, err := s.getVersions(ctx, artifact.ID)
			if err != nil {
				s.logger.WarnContext(ctx, "failed to get versions for export",
					slog.String("artifact_id", artifact.ID),
					slog.String("error", err.Error()),
				)
				continue
			}
			if len(artifactVersions) > 0 {
				versions[artifact.ID] = artifactVersions
				totalVersions += len(artifactVersions)
			}
		}
		archive.Versions = versions
		archive.Metadata.VersionCount = totalVersions
	}

	// Export links if requested
	if opts.IncludeLinks {
		links := make([]*models.DocumentLink, 0)
		for _, artifact := range artifacts {
			artifactLinks, err := s.linkStore.FindByArtifact(ctx, artifact.ID)
			if err != nil {
				s.logger.WarnContext(ctx, "failed to get links for export",
					slog.String("artifact_id", artifact.ID),
					slog.String("error", err.Error()),
				)
				continue
			}
			links = append(links, artifactLinks...)
		}
		archive.Links = links
		archive.Metadata.LinkCount = len(links)
	}

	s.logger.InfoContext(ctx, "export complete",
		slog.Int("artifacts", len(artifacts)),
		slog.Int("versions", archive.Metadata.VersionCount),
		slog.Int("links", archive.Metadata.LinkCount),
	)

	span.SetAttributes(
		attribute.Int("artifacts.count", len(artifacts)),
		attribute.Int("versions.count", archive.Metadata.VersionCount),
		attribute.Int("links.count", archive.Metadata.LinkCount),
	)
	span.SetStatus(codes.Ok, "export complete")

	return archive, nil
}

// getVersions retrieves all versions for an artifact.
func (s *ExportService) getVersions(ctx context.Context, artifactID string) ([]*models.ArtifactVersion, error) {
	versionNums, err := s.versionStore.ListVersions(ctx, artifactID)
	if err != nil {
		return nil, err
	}

	versions := make([]*models.ArtifactVersion, 0, len(versionNums))
	for _, num := range versionNums {
		version, err := s.versionStore.GetVersion(ctx, artifactID, num)
		if err != nil {
			continue
		}
		versions = append(versions, version)
	}

	return versions, nil
}

// ToJSON converts the archive to JSON bytes.
func (a *ExportArchive) ToJSON() ([]byte, error) {
	return json.MarshalIndent(a, "", "  ")
}

// ParseExportArchive parses JSON bytes into an ExportArchive.
func ParseExportArchive(data []byte) (*ExportArchive, error) {
	var archive ExportArchive
	if err := json.Unmarshal(data, &archive); err != nil {
		return nil, fmt.Errorf("failed to parse export archive: %w", err)
	}
	return &archive, nil
}
