package models

import (
	"errors"
	"math"
	"time"
)

// Quality score validation constants.
const (
	QualityScoreMin       = 0.0
	QualityScoreMax       = 1.0
	QualityScorePrecision = 4 // decimal places
)

// Quality score errors.
var (
	ErrInvalidScore       = errors.New("score must be between 0.0 and 1.0")
	ErrQualityNotAssessed = errors.New("artifact has no quality score assigned")
)

// QualityScore represents the current quality assessment for an artifact.
type QualityScore struct {
	// Value is the quality score between 0.0 and 1.0.
	Value float64 `json:"value"`

	// Assessor is who assigned this score.
	Assessor string `json:"assessor"`

	// Timestamp is when the score was assigned.
	Timestamp time.Time `json:"timestamp"`
}

// QualityHistoryEntry represents a single quality score change.
type QualityHistoryEntry struct {
	// PreviousScore is the score before this change (nil for first entry).
	PreviousScore *float64 `json:"previousScore"`

	// NewScore is the score after this change.
	NewScore float64 `json:"newScore"`

	// Reason explains why the score was changed.
	Reason string `json:"reason,omitempty"`

	// Assessor is who made this change.
	Assessor string `json:"assessor"`

	// Timestamp is when the change was made.
	Timestamp time.Time `json:"timestamp"`
}

// ArtifactQualityData contains an artifact's quality score and history.
type ArtifactQualityData struct {
	// ArtifactID is the reference to the artifact.
	ArtifactID string `json:"artifactId"`

	// CurrentScore is the current quality score (nil if never assessed).
	CurrentScore *QualityScore `json:"currentScore"`

	// History is the complete list of score changes in chronological order.
	History []QualityHistoryEntry `json:"history"`
}

// ValidateQualityScore checks if a quality score is within valid range.
func ValidateQualityScore(score float64) error {
	if score < QualityScoreMin || score > QualityScoreMax {
		return ErrInvalidScore
	}
	return nil
}

// RoundQualityScore rounds a score to the configured precision.
func RoundQualityScore(score float64) float64 {
	multiplier := math.Pow(10, float64(QualityScorePrecision))
	return math.Round(score*multiplier) / multiplier
}

// Validate validates the QualityScore struct.
func (q *QualityScore) Validate() error {
	if err := ValidateQualityScore(q.Value); err != nil {
		return err
	}
	if q.Assessor == "" {
		return errors.New("assessor is required")
	}
	if q.Timestamp.IsZero() {
		return errors.New("timestamp is required")
	}
	return nil
}

// Validate validates the QualityHistoryEntry struct.
func (e *QualityHistoryEntry) Validate() error {
	if err := ValidateQualityScore(e.NewScore); err != nil {
		return err
	}
	if e.PreviousScore != nil {
		if err := ValidateQualityScore(*e.PreviousScore); err != nil {
			return err
		}
	}
	if e.Assessor == "" {
		return errors.New("assessor is required")
	}
	if e.Timestamp.IsZero() {
		return errors.New("timestamp is required")
	}
	return nil
}

// Validate validates the ArtifactQualityData struct.
func (d *ArtifactQualityData) Validate() error {
	if d.ArtifactID == "" {
		return errors.New("artifact ID is required")
	}
	if !artifactIDPattern.MatchString(d.ArtifactID) {
		return errors.New("artifact ID must match pattern art-<8 hex chars>")
	}

	// Validate current score if present
	if d.CurrentScore != nil {
		if err := d.CurrentScore.Validate(); err != nil {
			return err
		}
	}

	// Validate history entries
	for i, entry := range d.History {
		if err := entry.Validate(); err != nil {
			return errors.New("invalid history entry " + string(rune(i)) + ": " + err.Error())
		}
	}

	// If history is not empty, current score should match last entry
	if len(d.History) > 0 && d.CurrentScore != nil {
		lastEntry := d.History[len(d.History)-1]
		if d.CurrentScore.Value != lastEntry.NewScore {
			return errors.New("current score must match last history entry")
		}
	}

	return nil
}

// NewArtifactQualityData creates a new quality data container for an artifact.
func NewArtifactQualityData(artifactID string) *ArtifactQualityData {
	return &ArtifactQualityData{
		ArtifactID:   artifactID,
		CurrentScore: nil,
		History:      []QualityHistoryEntry{},
	}
}

// SetScore updates the quality score and appends to history.
func (d *ArtifactQualityData) SetScore(score float64, reason, assessor string) error {
	if err := ValidateQualityScore(score); err != nil {
		return err
	}
	if assessor == "" {
		assessor = "anonymous"
	}

	// Round to precision
	score = RoundQualityScore(score)

	now := time.Now().UTC()

	// Create history entry
	entry := QualityHistoryEntry{
		NewScore:  score,
		Reason:    reason,
		Assessor:  assessor,
		Timestamp: now,
	}

	// Set previous score if exists
	if d.CurrentScore != nil {
		prev := d.CurrentScore.Value
		entry.PreviousScore = &prev
	}

	// Update current score
	d.CurrentScore = &QualityScore{
		Value:     score,
		Assessor:  assessor,
		Timestamp: now,
	}

	// Append to history
	d.History = append(d.History, entry)

	return nil
}

// HasScore returns true if the artifact has been assessed.
func (d *ArtifactQualityData) HasScore() bool {
	return d.CurrentScore != nil
}

// GetInterpretation returns a human-readable interpretation of the score.
func GetInterpretation(score float64) string {
	switch {
	case score >= 0.9:
		return "Apodictically certain (proven, undeniable)"
	case score >= 0.7:
		return "High confidence (well-verified)"
	case score >= 0.5:
		return "Moderate confidence (reasonable support)"
	case score >= 0.3:
		return "Low confidence (limited support)"
	case score >= 0.1:
		return "Very low confidence (questionable)"
	default:
		return "Verified to be false or misleading"
	}
}
