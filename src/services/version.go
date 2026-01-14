package services

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/storage"
)

// VersionService handles version operations.
type VersionService struct {
	versionStore  storage.VersionStore
	artifactStore storage.ArtifactStore
	logger        *slog.Logger
}

// NewVersionService creates a new version service.
func NewVersionService(versionStore storage.VersionStore, artifactStore storage.ArtifactStore, logger *slog.Logger) *VersionService {
	if logger == nil {
		logger = slog.Default()
	}
	return &VersionService{
		versionStore:  versionStore,
		artifactStore: artifactStore,
		logger:        logger,
	}
}

// CreateSnapshot creates a version snapshot of an artifact.
func (s *VersionService) CreateSnapshot(ctx context.Context, artifact *models.Artifact, changeReason string) (*models.ArtifactVersion, error) {
	ctx, span := tracer.Start(ctx, "VersionService.CreateSnapshot",
		trace.WithAttributes(
			attribute.String("artifact.id", artifact.ID),
			attribute.Int("version", artifact.Version),
		))
	defer span.End()

	version := &models.ArtifactVersion{
		ArtifactID:   artifact.ID,
		Version:      artifact.Version,
		Title:        artifact.Title,
		Content:      artifact.Content,
		Confidence:   artifact.Confidence,
		Tags:         artifact.Tags,
		ChangeReason: changeReason,
		CreatedAt:    artifact.ModifiedAt,
	}

	if err := s.versionStore.SaveVersion(ctx, artifact.ID, version); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "save version failed")
		return nil, fmt.Errorf("failed to save version snapshot: %w", err)
	}

	s.logger.InfoContext(ctx, "version snapshot created",
		slog.String("artifact_id", artifact.ID),
		slog.Int("version", artifact.Version),
	)

	span.SetStatus(codes.Ok, "snapshot created")
	return version, nil
}

// GetHistory returns all version numbers for an artifact.
func (s *VersionService) GetHistory(ctx context.Context, artifactID string) ([]*models.ArtifactVersion, error) {
	ctx, span := tracer.Start(ctx, "VersionService.GetHistory",
		trace.WithAttributes(attribute.String("artifact.id", artifactID)))
	defer span.End()

	versionNums, err := s.versionStore.ListVersions(ctx, artifactID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "list versions failed")
		return nil, err
	}

	versions := make([]*models.ArtifactVersion, 0, len(versionNums))
	for _, num := range versionNums {
		version, err := s.versionStore.GetVersion(ctx, artifactID, num)
		if err != nil {
			s.logger.WarnContext(ctx, "failed to get version",
				slog.String("artifact_id", artifactID),
				slog.Int("version", num),
				slog.String("error", err.Error()),
			)
			continue
		}
		versions = append(versions, version)
	}

	span.SetAttributes(attribute.Int("versions.count", len(versions)))
	span.SetStatus(codes.Ok, "history retrieved")
	return versions, nil
}

// GetVersion returns a specific version of an artifact.
func (s *VersionService) GetVersion(ctx context.Context, artifactID string, versionNum int) (*models.ArtifactVersion, error) {
	ctx, span := tracer.Start(ctx, "VersionService.GetVersion",
		trace.WithAttributes(
			attribute.String("artifact.id", artifactID),
			attribute.Int("version", versionNum),
		))
	defer span.End()

	version, err := s.versionStore.GetVersion(ctx, artifactID, versionNum)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "get version failed")
		return nil, err
	}

	span.SetStatus(codes.Ok, "version retrieved")
	return version, nil
}

// DiffResult contains the differences between two versions.
type DiffResult struct {
	ArtifactID   string   `json:"artifactId"`
	FromVersion  int      `json:"fromVersion"`
	ToVersion    int      `json:"toVersion"`
	TitleChanged bool     `json:"titleChanged"`
	OldTitle     string   `json:"oldTitle,omitempty"`
	NewTitle     string   `json:"newTitle,omitempty"`
	ContentDiff  []string `json:"contentDiff,omitempty"`
	TagsAdded    []string `json:"tagsAdded,omitempty"`
	TagsRemoved  []string `json:"tagsRemoved,omitempty"`
}

// Diff compares two versions and returns the differences.
func (s *VersionService) Diff(ctx context.Context, artifactID string, fromVersion, toVersion int) (*DiffResult, error) {
	ctx, span := tracer.Start(ctx, "VersionService.Diff",
		trace.WithAttributes(
			attribute.String("artifact.id", artifactID),
			attribute.Int("from_version", fromVersion),
			attribute.Int("to_version", toVersion),
		))
	defer span.End()

	from, err := s.versionStore.GetVersion(ctx, artifactID, fromVersion)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "get from version failed")
		return nil, fmt.Errorf("failed to get version %d: %w", fromVersion, err)
	}

	to, err := s.versionStore.GetVersion(ctx, artifactID, toVersion)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "get to version failed")
		return nil, fmt.Errorf("failed to get version %d: %w", toVersion, err)
	}

	result := &DiffResult{
		ArtifactID:  artifactID,
		FromVersion: fromVersion,
		ToVersion:   toVersion,
	}

	// Title comparison
	if from.Title != to.Title {
		result.TitleChanged = true
		result.OldTitle = from.Title
		result.NewTitle = to.Title
	}

	// Content comparison (simple line-by-line diff)
	if from.Content != to.Content {
		result.ContentDiff = s.simpleLineDiff(from.Content, to.Content)
	}

	// Tags comparison
	result.TagsAdded, result.TagsRemoved = s.diffTags(from.Tags, to.Tags)

	span.SetStatus(codes.Ok, "diff computed")
	return result, nil
}

// simpleLineDiff returns a simple line-by-line diff.
func (s *VersionService) simpleLineDiff(old, new string) []string {
	oldLines := strings.Split(old, "\n")
	newLines := strings.Split(new, "\n")

	var diff []string

	// Simple diff - show removed and added lines
	oldSet := make(map[string]bool)
	for _, line := range oldLines {
		oldSet[line] = true
	}

	newSet := make(map[string]bool)
	for _, line := range newLines {
		newSet[line] = true
	}

	for _, line := range oldLines {
		if !newSet[line] && line != "" {
			diff = append(diff, "- "+line)
		}
	}

	for _, line := range newLines {
		if !oldSet[line] && line != "" {
			diff = append(diff, "+ "+line)
		}
	}

	return diff
}

// diffTags returns added and removed tags.
func (s *VersionService) diffTags(oldTags, newTags []string) (added, removed []string) {
	oldSet := make(map[string]bool)
	for _, tag := range oldTags {
		oldSet[tag] = true
	}

	newSet := make(map[string]bool)
	for _, tag := range newTags {
		newSet[tag] = true
	}

	for _, tag := range oldTags {
		if !newSet[tag] {
			removed = append(removed, tag)
		}
	}

	for _, tag := range newTags {
		if !oldSet[tag] {
			added = append(added, tag)
		}
	}

	return added, removed
}
