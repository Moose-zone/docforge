package services

import (
	"context"
	"fmt"
	"log/slog"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/search"
	"github.com/docforge/research/src/storage"
)

// ConflictPolicy defines how to handle import conflicts.
type ConflictPolicy string

const (
	// ConflictSkip skips conflicting artifacts.
	ConflictSkip ConflictPolicy = "skip"

	// ConflictOverwrite overwrites existing artifacts.
	ConflictOverwrite ConflictPolicy = "overwrite"

	// ConflictRename creates new artifacts with new IDs.
	ConflictRename ConflictPolicy = "rename"
)

// ImportResult contains the results of an import operation.
type ImportResult struct {
	Imported   int               `json:"imported"`
	Skipped    int               `json:"skipped"`
	Overwritten int              `json:"overwritten"`
	Renamed    int               `json:"renamed"`
	Errors     []string          `json:"errors,omitempty"`
	IDMappings map[string]string `json:"idMappings,omitempty"` // old ID -> new ID for renamed
}

// ImportService handles import operations.
type ImportService struct {
	artifactStore storage.ArtifactStore
	versionStore  storage.VersionStore
	linkStore     storage.LinkStore
	searchIndex   *search.Index
	logger        *slog.Logger
}

// NewImportService creates a new import service.
func NewImportService(
	artifactStore storage.ArtifactStore,
	versionStore storage.VersionStore,
	linkStore storage.LinkStore,
	searchIndex *search.Index,
	logger *slog.Logger,
) *ImportService {
	if logger == nil {
		logger = slog.Default()
	}
	return &ImportService{
		artifactStore: artifactStore,
		versionStore:  versionStore,
		linkStore:     linkStore,
		searchIndex:   searchIndex,
		logger:        logger,
	}
}

// ImportOptions contains options for importing.
type ImportOptions struct {
	// ConflictPolicy defines how to handle conflicts.
	ConflictPolicy ConflictPolicy

	// DryRun simulates the import without making changes.
	DryRun bool

	// IncludeVersions imports version history.
	IncludeVersions bool

	// IncludeLinks imports document links.
	IncludeLinks bool
}

// Import imports an archive into the research library.
func (s *ImportService) Import(ctx context.Context, archive *ExportArchive, opts ImportOptions) (*ImportResult, error) {
	ctx, span := tracer.Start(ctx, "ImportService.Import",
		trace.WithAttributes(
			attribute.String("conflict_policy", string(opts.ConflictPolicy)),
			attribute.Bool("dry_run", opts.DryRun),
		))
	defer span.End()

	s.logger.InfoContext(ctx, "starting import",
		slog.String("conflict_policy", string(opts.ConflictPolicy)),
		slog.Bool("dry_run", opts.DryRun),
		slog.Int("artifacts", len(archive.Artifacts)),
	)

	result := &ImportResult{
		IDMappings: make(map[string]string),
	}

	// Import artifacts
	for _, artifact := range archive.Artifacts {
		if err := s.importArtifact(ctx, artifact, opts, result); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("artifact %s: %s", artifact.ID, err.Error()))
		}
	}

	// Import versions if requested
	if opts.IncludeVersions && archive.Versions != nil {
		for artifactID, versions := range archive.Versions {
			// Use mapped ID if artifact was renamed
			targetID := artifactID
			if mappedID, ok := result.IDMappings[artifactID]; ok {
				targetID = mappedID
			}

			for _, version := range versions {
				if err := s.importVersion(ctx, targetID, version, opts, result); err != nil {
					result.Errors = append(result.Errors, fmt.Sprintf("version %s v%d: %s", artifactID, version.Version, err.Error()))
				}
			}
		}
	}

	// Import links if requested
	if opts.IncludeLinks && archive.Links != nil {
		for _, link := range archive.Links {
			if err := s.importLink(ctx, link, opts, result); err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("link %s: %s", link.ID, err.Error()))
			}
		}
	}

	// Rebuild search index if not dry run
	if !opts.DryRun && s.searchIndex != nil {
		if err := s.rebuildIndex(ctx); err != nil {
			s.logger.WarnContext(ctx, "failed to rebuild search index",
				slog.String("error", err.Error()),
			)
		}
	}

	s.logger.InfoContext(ctx, "import complete",
		slog.Int("imported", result.Imported),
		slog.Int("skipped", result.Skipped),
		slog.Int("overwritten", result.Overwritten),
		slog.Int("renamed", result.Renamed),
		slog.Int("errors", len(result.Errors)),
	)

	span.SetAttributes(
		attribute.Int("imported", result.Imported),
		attribute.Int("skipped", result.Skipped),
		attribute.Int("errors", len(result.Errors)),
	)
	span.SetStatus(codes.Ok, "import complete")

	return result, nil
}

// importArtifact imports a single artifact.
func (s *ImportService) importArtifact(ctx context.Context, artifact *models.Artifact, opts ImportOptions, result *ImportResult) error {
	// Check if artifact exists
	exists, err := s.artifactStore.Exists(ctx, artifact.ID)
	if err != nil {
		return err
	}

	if exists {
		switch opts.ConflictPolicy {
		case ConflictSkip:
			result.Skipped++
			s.logger.DebugContext(ctx, "skipping existing artifact",
				slog.String("id", artifact.ID),
			)
			return nil

		case ConflictOverwrite:
			if !opts.DryRun {
				if err := s.artifactStore.Save(ctx, artifact); err != nil {
					return err
				}
			}
			result.Overwritten++
			s.logger.DebugContext(ctx, "overwriting existing artifact",
				slog.String("id", artifact.ID),
			)
			return nil

		case ConflictRename:
			// Generate new ID
			newID, err := models.GenerateArtifactID()
			if err != nil {
				return err
			}
			oldID := artifact.ID
			artifact.ID = newID
			result.IDMappings[oldID] = newID

			if !opts.DryRun {
				if err := s.artifactStore.Save(ctx, artifact); err != nil {
					return err
				}
			}
			result.Renamed++
			s.logger.DebugContext(ctx, "renamed artifact",
				slog.String("old_id", oldID),
				slog.String("new_id", newID),
			)
			return nil
		}
	}

	// New artifact
	if !opts.DryRun {
		if err := s.artifactStore.Save(ctx, artifact); err != nil {
			return err
		}
	}
	result.Imported++
	return nil
}

// importVersion imports a single version.
func (s *ImportService) importVersion(ctx context.Context, artifactID string, version *models.ArtifactVersion, opts ImportOptions, result *ImportResult) error {
	if opts.DryRun {
		return nil
	}

	// Update artifact ID in version if it was renamed
	version.ArtifactID = artifactID

	return s.versionStore.SaveVersion(ctx, artifactID, version)
}

// importLink imports a single link.
func (s *ImportService) importLink(ctx context.Context, link *models.DocumentLink, opts ImportOptions, result *ImportResult) error {
	if opts.DryRun {
		return nil
	}

	// Update artifact ID if it was renamed
	if mappedID, ok := result.IDMappings[link.ArtifactID]; ok {
		link.ArtifactID = mappedID
	}

	// Generate new link ID to avoid conflicts
	newID, err := models.GenerateLinkID()
	if err != nil {
		return err
	}
	link.ID = newID

	return s.linkStore.SaveLink(ctx, link)
}

// rebuildIndex rebuilds the search index for all artifacts.
func (s *ImportService) rebuildIndex(ctx context.Context) error {
	if s.searchIndex == nil {
		return nil
	}

	s.logger.InfoContext(ctx, "rebuilding search index")

	ids, err := s.artifactStore.List(ctx)
	if err != nil {
		return err
	}

	indexer := search.NewIndexer(s.searchIndex)
	for _, id := range ids {
		artifact, err := s.artifactStore.Get(ctx, id)
		if err != nil {
			continue
		}
		if err := indexer.Index(ctx, artifact); err != nil {
			s.logger.WarnContext(ctx, "failed to index artifact",
				slog.String("id", id),
				slog.String("error", err.Error()),
			)
		}
	}

	s.logger.InfoContext(ctx, "search index rebuilt",
		slog.Int("artifacts", len(ids)),
	)

	return nil
}
