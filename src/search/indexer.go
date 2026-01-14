package search

import (
	"context"
	"fmt"

	"github.com/docforge/research/src/models"
)

// IndexableArtifact is the structure indexed in Bleve.
type IndexableArtifact struct {
	ID               string   `json:"id"`
	Title            string   `json:"title"`
	Content          string   `json:"content"`
	Tags             []string `json:"tags"`
	Confidence       string   `json:"confidence"`
	SourceType       string   `json:"sourceType"`
	ContentStatus    string   `json:"contentStatus"`
	CreatedAt        string   `json:"createdAt"`
	ModifiedAt       string   `json:"modifiedAt"`
	QualityScore     *float64 `json:"qualityScore,omitempty"`
	QualityAssessor  string   `json:"qualityAssessor,omitempty"`
	QualityTimestamp string   `json:"qualityTimestamp,omitempty"`
}

// Indexer handles indexing artifacts.
type Indexer struct {
	index *Index
}

// NewIndexer creates a new indexer.
func NewIndexer(index *Index) *Indexer {
	return &Indexer{index: index}
}

// Index adds or updates an artifact in the index.
func (i *Indexer) Index(ctx context.Context, artifact *models.Artifact) error {
	if artifact == nil {
		return fmt.Errorf("artifact is nil")
	}

	doc := IndexableArtifact{
		ID:            artifact.ID,
		Title:         artifact.Title,
		Content:       artifact.Content,
		Tags:          artifact.Tags,
		Confidence:    string(artifact.Confidence),
		SourceType:    string(artifact.SourceRef.SourceType),
		ContentStatus: string(artifact.ContentStatus),
		CreatedAt:     artifact.CreatedAt.Format("2006-01-02T15:04:05Z"),
		ModifiedAt:    artifact.ModifiedAt.Format("2006-01-02T15:04:05Z"),
	}

	if err := i.index.Bleve().Index(artifact.ID, doc); err != nil {
		return fmt.Errorf("failed to index artifact %s: %w", artifact.ID, err)
	}

	return nil
}

// Delete removes an artifact from the index.
func (i *Indexer) Delete(ctx context.Context, id string) error {
	if err := i.index.Bleve().Delete(id); err != nil {
		return fmt.Errorf("failed to delete artifact %s from index: %w", id, err)
	}
	return nil
}

// Reindex removes and re-adds an artifact.
func (i *Indexer) Reindex(ctx context.Context, artifact *models.Artifact) error {
	// Delete first (ignore errors if not found)
	_ = i.index.Bleve().Delete(artifact.ID)
	return i.Index(ctx, artifact)
}

// IndexWithQuality adds or updates an artifact with quality score data.
func (i *Indexer) IndexWithQuality(ctx context.Context, artifact *models.Artifact, quality *models.QualityScore) error {
	if artifact == nil {
		return fmt.Errorf("artifact is nil")
	}

	doc := IndexableArtifact{
		ID:            artifact.ID,
		Title:         artifact.Title,
		Content:       artifact.Content,
		Tags:          artifact.Tags,
		Confidence:    string(artifact.Confidence),
		SourceType:    string(artifact.SourceRef.SourceType),
		ContentStatus: string(artifact.ContentStatus),
		CreatedAt:     artifact.CreatedAt.Format("2006-01-02T15:04:05Z"),
		ModifiedAt:    artifact.ModifiedAt.Format("2006-01-02T15:04:05Z"),
	}

	// Add quality score data if present
	if quality != nil {
		doc.QualityScore = &quality.Value
		doc.QualityAssessor = quality.Assessor
		doc.QualityTimestamp = quality.Timestamp.Format("2006-01-02T15:04:05Z")
	}

	if err := i.index.Bleve().Index(artifact.ID, doc); err != nil {
		return fmt.Errorf("failed to index artifact %s: %w", artifact.ID, err)
	}

	return nil
}

// UpdateQualityScore updates the quality score for an indexed artifact.
func (i *Indexer) UpdateQualityScore(ctx context.Context, artifact *models.Artifact, quality *models.QualityScore) error {
	return i.IndexWithQuality(ctx, artifact, quality)
}
