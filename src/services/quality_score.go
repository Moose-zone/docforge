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

// QualityScoreService handles quality score operations.
type QualityScoreService struct {
	qualityStore  storage.QualityScoreStore
	artifactStore storage.ArtifactStore
	indexPath     string
	logger        *slog.Logger
}

// NewQualityScoreService creates a new quality score service.
func NewQualityScoreService(
	qualityStore storage.QualityScoreStore,
	artifactStore storage.ArtifactStore,
	logger *slog.Logger,
) *QualityScoreService {
	if logger == nil {
		logger = slog.Default()
	}
	return &QualityScoreService{
		qualityStore:  qualityStore,
		artifactStore: artifactStore,
		logger:        logger,
	}
}

// WithIndexPath sets the path for updating the search index.
func (s *QualityScoreService) WithIndexPath(path string) *QualityScoreService {
	s.indexPath = path
	return s
}

// SetQualityScoreOptions contains options for setting a quality score.
type SetQualityScoreOptions struct {
	ArtifactID string
	Score      float64
	Reason     string
	Assessor   string
}

// SetQualityScoreResult contains the result of setting a quality score.
type SetQualityScoreResult struct {
	ArtifactID    string
	Score         float64
	Assessor      string
	PreviousScore *float64
}

// SetQualityScore assigns or updates the quality score for an artifact.
func (s *QualityScoreService) SetQualityScore(ctx context.Context, opts SetQualityScoreOptions) (*SetQualityScoreResult, error) {
	ctx, span := tracer.Start(ctx, "QualityScoreService.SetQualityScore",
		trace.WithAttributes(
			attribute.String("artifact.id", opts.ArtifactID),
			attribute.Float64("score", opts.Score),
		))
	defer span.End()

	s.logger.InfoContext(ctx, "setting quality score",
		slog.String("artifact_id", opts.ArtifactID),
		slog.Float64("score", opts.Score),
		slog.String("assessor", opts.Assessor),
	)

	// Validate score range
	if err := models.ValidateQualityScore(opts.Score); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "invalid score")
		return nil, err
	}

	// Verify artifact exists
	exists, err := s.artifactStore.Exists(ctx, opts.ArtifactID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to check artifact")
		return nil, fmt.Errorf("failed to check artifact existence: %w", err)
	}
	if !exists {
		err := fmt.Errorf("artifact not found: %s", opts.ArtifactID)
		span.RecordError(err)
		span.SetStatus(codes.Error, "artifact not found")
		return nil, err
	}

	// Get existing quality data
	data, err := s.qualityStore.Get(ctx, opts.ArtifactID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to get quality data")
		return nil, fmt.Errorf("failed to get quality data: %w", err)
	}

	// Capture previous score for result
	var previousScore *float64
	if data.HasScore() {
		prev := data.CurrentScore.Value
		previousScore = &prev
	}

	// Set new score
	assessor := opts.Assessor
	if assessor == "" {
		assessor = "anonymous"
	}

	if err := data.SetScore(opts.Score, opts.Reason, assessor); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to set score")
		return nil, fmt.Errorf("failed to set score: %w", err)
	}

	// Save quality data
	if err := s.qualityStore.Save(ctx, data); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to save quality data")
		return nil, fmt.Errorf("failed to save quality data: %w", err)
	}

	// Update search index if path is configured
	if s.indexPath != "" {
		artifact, err := s.artifactStore.Get(ctx, opts.ArtifactID)
		if err == nil {
			if idx, err := search.OpenIndex(s.indexPath); err == nil {
				indexer := search.NewIndexer(idx)
				if err := indexer.IndexWithQuality(ctx, artifact, data.CurrentScore); err != nil {
					s.logger.WarnContext(ctx, "failed to update search index",
						slog.String("artifact_id", opts.ArtifactID),
						slog.String("error", err.Error()),
					)
				}
				idx.Close()
			}
		}
	}

	s.logger.InfoContext(ctx, "quality score set",
		slog.String("artifact_id", opts.ArtifactID),
		slog.Float64("score", data.CurrentScore.Value),
	)

	span.SetStatus(codes.Ok, "quality score set")
	return &SetQualityScoreResult{
		ArtifactID:    opts.ArtifactID,
		Score:         data.CurrentScore.Value,
		Assessor:      data.CurrentScore.Assessor,
		PreviousScore: previousScore,
	}, nil
}

// GetQualityScore retrieves the current quality score for an artifact.
func (s *QualityScoreService) GetQualityScore(ctx context.Context, artifactID string) (*models.QualityScore, error) {
	ctx, span := tracer.Start(ctx, "QualityScoreService.GetQualityScore",
		trace.WithAttributes(attribute.String("artifact.id", artifactID)))
	defer span.End()

	// Verify artifact exists
	exists, err := s.artifactStore.Exists(ctx, artifactID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to check artifact")
		return nil, fmt.Errorf("failed to check artifact existence: %w", err)
	}
	if !exists {
		err := fmt.Errorf("artifact not found: %s", artifactID)
		span.RecordError(err)
		span.SetStatus(codes.Error, "artifact not found")
		return nil, err
	}

	// Get quality data
	data, err := s.qualityStore.Get(ctx, artifactID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to get quality data")
		return nil, fmt.Errorf("failed to get quality data: %w", err)
	}

	if !data.HasScore() {
		span.SetStatus(codes.Ok, "no score assigned")
		return nil, models.ErrQualityNotAssessed
	}

	span.SetStatus(codes.Ok, "quality score retrieved")
	return data.CurrentScore, nil
}

// GetQualityHistory retrieves the quality score history for an artifact.
func (s *QualityScoreService) GetQualityHistory(ctx context.Context, artifactID string) (*models.ArtifactQualityData, error) {
	ctx, span := tracer.Start(ctx, "QualityScoreService.GetQualityHistory",
		trace.WithAttributes(attribute.String("artifact.id", artifactID)))
	defer span.End()

	// Verify artifact exists
	exists, err := s.artifactStore.Exists(ctx, artifactID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to check artifact")
		return nil, fmt.Errorf("failed to check artifact existence: %w", err)
	}
	if !exists {
		err := fmt.Errorf("artifact not found: %s", artifactID)
		span.RecordError(err)
		span.SetStatus(codes.Error, "artifact not found")
		return nil, err
	}

	// Get quality data
	data, err := s.qualityStore.Get(ctx, artifactID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to get quality data")
		return nil, fmt.Errorf("failed to get quality data: %w", err)
	}

	span.SetAttributes(attribute.Int("history.count", len(data.History)))
	span.SetStatus(codes.Ok, "quality history retrieved")
	return data, nil
}
