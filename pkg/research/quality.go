package research

import (
	"context"
	"time"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/services"
	"github.com/docforge/research/src/storage"
)

// SetQualityScoreInput contains the input for setting a quality score.
type SetQualityScoreInput struct {
	// ArtifactID is the target artifact (required).
	ArtifactID string

	// Score is the quality value between 0.0 and 1.0 (required).
	Score float64

	// Reason explains why this score was assigned (optional but recommended).
	Reason string

	// Assessor identifies who made this assessment (optional, defaults to "anonymous").
	Assessor string
}

// SetQualityScoreResult contains the result of setting a quality score.
type SetQualityScoreResult struct {
	// ArtifactID is the artifact that was scored.
	ArtifactID string

	// Score is the assigned quality score.
	Score float64

	// Assessor is who made the assessment.
	Assessor string

	// Timestamp is when the score was assigned.
	Timestamp time.Time

	// PreviousScore is the score before this update (nil if first assessment).
	PreviousScore *float64
}

// SetQualityScore assigns or updates the quality score for an artifact.
func (c *Client) SetQualityScore(ctx context.Context, input SetQualityScoreInput) (*SetQualityScoreResult, error) {
	artifactStore := storage.NewFileArtifactStore(c.paths)
	qualityStore := storage.NewFileQualityScoreStore(c.paths)
	svc := services.NewQualityScoreService(qualityStore, artifactStore, c.logger.Logger).
		WithIndexPath(c.paths.IndexPath())

	result, err := svc.SetQualityScore(ctx, services.SetQualityScoreOptions{
		ArtifactID: input.ArtifactID,
		Score:      input.Score,
		Reason:     input.Reason,
		Assessor:   input.Assessor,
	})
	if err != nil {
		return nil, err
	}

	return &SetQualityScoreResult{
		ArtifactID:    result.ArtifactID,
		Score:         result.Score,
		Assessor:      result.Assessor,
		Timestamp:     time.Now().UTC(),
		PreviousScore: result.PreviousScore,
	}, nil
}

// QualityScore represents the current quality assessment for an artifact.
type QualityScore struct {
	// Value is the quality score between 0.0 and 1.0.
	Value float64

	// Assessor is who assigned this score.
	Assessor string

	// Timestamp is when the score was assigned.
	Timestamp time.Time
}

// GetQualityScore retrieves the current quality score for an artifact.
func (c *Client) GetQualityScore(ctx context.Context, artifactID string) (*QualityScore, error) {
	artifactStore := storage.NewFileArtifactStore(c.paths)
	qualityStore := storage.NewFileQualityScoreStore(c.paths)
	svc := services.NewQualityScoreService(qualityStore, artifactStore, c.logger.Logger)

	score, err := svc.GetQualityScore(ctx, artifactID)
	if err != nil {
		return nil, err
	}

	return &QualityScore{
		Value:     score.Value,
		Assessor:  score.Assessor,
		Timestamp: score.Timestamp,
	}, nil
}

// QualityHistoryEntry represents a single quality score change.
type QualityHistoryEntry struct {
	// PreviousScore is the score before this change (nil for first entry).
	PreviousScore *float64

	// NewScore is the score after this change.
	NewScore float64

	// Reason explains why the score was changed.
	Reason string

	// Assessor is who made this change.
	Assessor string

	// Timestamp is when the change was made.
	Timestamp time.Time
}

// QualityHistory contains the complete quality score history for an artifact.
type QualityHistory struct {
	// ArtifactID is the artifact this history belongs to.
	ArtifactID string

	// CurrentScore is the current quality score (nil if never assessed).
	CurrentScore *QualityScore

	// Entries is the complete list of score changes in chronological order.
	Entries []QualityHistoryEntry
}

// GetQualityHistory retrieves the complete quality score history for an artifact.
func (c *Client) GetQualityHistory(ctx context.Context, artifactID string) (*QualityHistory, error) {
	artifactStore := storage.NewFileArtifactStore(c.paths)
	qualityStore := storage.NewFileQualityScoreStore(c.paths)
	svc := services.NewQualityScoreService(qualityStore, artifactStore, c.logger.Logger)

	data, err := svc.GetQualityHistory(ctx, artifactID)
	if err != nil {
		return nil, err
	}

	history := &QualityHistory{
		ArtifactID: data.ArtifactID,
		Entries:    make([]QualityHistoryEntry, len(data.History)),
	}

	if data.CurrentScore != nil {
		history.CurrentScore = &QualityScore{
			Value:     data.CurrentScore.Value,
			Assessor:  data.CurrentScore.Assessor,
			Timestamp: data.CurrentScore.Timestamp,
		}
	}

	for i, entry := range data.History {
		history.Entries[i] = QualityHistoryEntry{
			PreviousScore: entry.PreviousScore,
			NewScore:      entry.NewScore,
			Reason:        entry.Reason,
			Assessor:      entry.Assessor,
			Timestamp:     entry.Timestamp,
		}
	}

	return history, nil
}

// GetInterpretation returns a human-readable interpretation of a quality score.
func GetInterpretation(score float64) string {
	return models.GetInterpretation(score)
}

// ErrQualityNotAssessed is returned when an artifact has no quality score.
var ErrQualityNotAssessed = models.ErrQualityNotAssessed

// ErrInvalidScore is returned when a score is outside the valid range.
var ErrInvalidScore = models.ErrInvalidScore
