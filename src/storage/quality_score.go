package storage

import (
	"context"
	"fmt"
	"os"

	"github.com/docforge/research/src/models"
)

// QualityScoreStore defines the interface for quality score persistence.
type QualityScoreStore interface {
	// Save persists quality data for an artifact.
	Save(ctx context.Context, data *models.ArtifactQualityData) error

	// Get retrieves quality data for an artifact.
	Get(ctx context.Context, artifactID string) (*models.ArtifactQualityData, error)

	// Exists checks if quality data exists for an artifact.
	Exists(ctx context.Context, artifactID string) (bool, error)

	// Delete removes quality data for an artifact.
	Delete(ctx context.Context, artifactID string) error
}

// FileQualityScoreStore implements QualityScoreStore using the filesystem.
type FileQualityScoreStore struct {
	paths *Paths
}

// NewFileQualityScoreStore creates a new file-based quality score store.
func NewFileQualityScoreStore(paths *Paths) *FileQualityScoreStore {
	return &FileQualityScoreStore{paths: paths}
}

// Save persists quality data for an artifact.
func (s *FileQualityScoreStore) Save(ctx context.Context, data *models.ArtifactQualityData) error {
	if data == nil {
		return fmt.Errorf("quality data is nil")
	}

	if err := data.Validate(); err != nil {
		return fmt.Errorf("invalid quality data: %w", err)
	}

	// Ensure artifact directory exists
	artifactDir := s.paths.ArtifactDir(data.ArtifactID)
	if err := os.MkdirAll(artifactDir, 0755); err != nil {
		return fmt.Errorf("failed to create artifact directory: %w", err)
	}

	// Write quality JSON
	qualityPath := s.paths.QualityPath(data.ArtifactID)
	if err := writeJSON(qualityPath, data); err != nil {
		return fmt.Errorf("failed to write quality data: %w", err)
	}

	return nil
}

// Get retrieves quality data for an artifact.
func (s *FileQualityScoreStore) Get(ctx context.Context, artifactID string) (*models.ArtifactQualityData, error) {
	qualityPath := s.paths.QualityPath(artifactID)

	var data models.ArtifactQualityData
	if err := readJSON(qualityPath, &data); err != nil {
		if os.IsNotExist(err) {
			// Return empty data for unassessed artifacts
			return models.NewArtifactQualityData(artifactID), nil
		}
		return nil, fmt.Errorf("failed to read quality data: %w", err)
	}

	return &data, nil
}

// Exists checks if quality data exists for an artifact.
func (s *FileQualityScoreStore) Exists(ctx context.Context, artifactID string) (bool, error) {
	qualityPath := s.paths.QualityPath(artifactID)
	_, err := os.Stat(qualityPath)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("failed to check quality data existence: %w", err)
	}
	return true, nil
}

// Delete removes quality data for an artifact.
func (s *FileQualityScoreStore) Delete(ctx context.Context, artifactID string) error {
	qualityPath := s.paths.QualityPath(artifactID)

	if err := os.Remove(qualityPath); err != nil {
		if os.IsNotExist(err) {
			return nil // Already deleted
		}
		return fmt.Errorf("failed to delete quality data: %w", err)
	}

	return nil
}
