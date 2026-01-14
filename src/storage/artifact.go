package storage

import (
	"context"
	"fmt"
	"os"

	"github.com/docforge/research/src/models"
)

// FileArtifactStore implements ArtifactStore using the filesystem.
type FileArtifactStore struct {
	paths *Paths
}

// NewFileArtifactStore creates a new file-based artifact store.
func NewFileArtifactStore(paths *Paths) *FileArtifactStore {
	return &FileArtifactStore{paths: paths}
}

// Save persists an artifact to storage.
func (s *FileArtifactStore) Save(ctx context.Context, artifact *models.Artifact) error {
	if artifact == nil {
		return fmt.Errorf("artifact is nil")
	}

	if err := artifact.Validate(); err != nil {
		return fmt.Errorf("invalid artifact: %w", err)
	}

	// Ensure artifact directory exists
	artifactDir := s.paths.ArtifactDir(artifact.ID)
	if err := os.MkdirAll(artifactDir, 0755); err != nil {
		return fmt.Errorf("failed to create artifact directory: %w", err)
	}

	// Write artifact JSON
	artifactPath := s.paths.ArtifactPath(artifact.ID)
	if err := writeJSON(artifactPath, artifact); err != nil {
		return fmt.Errorf("failed to write artifact: %w", err)
	}

	return nil
}

// Get retrieves an artifact by ID.
func (s *FileArtifactStore) Get(ctx context.Context, id string) (*models.Artifact, error) {
	artifactPath := s.paths.ArtifactPath(id)

	var artifact models.Artifact
	if err := readJSON(artifactPath, &artifact); err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("artifact not found: %s", id)
		}
		return nil, fmt.Errorf("failed to read artifact: %w", err)
	}

	return &artifact, nil
}

// Delete removes an artifact from storage.
func (s *FileArtifactStore) Delete(ctx context.Context, id string) error {
	artifactDir := s.paths.ArtifactDir(id)

	if err := os.RemoveAll(artifactDir); err != nil {
		return fmt.Errorf("failed to delete artifact directory: %w", err)
	}

	return nil
}

// List returns all artifact IDs in storage.
func (s *FileArtifactStore) List(ctx context.Context) ([]string, error) {
	entries, err := os.ReadDir(s.paths.Artifacts)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("failed to read artifacts directory: %w", err)
	}

	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			ids = append(ids, entry.Name())
		}
	}

	return ids, nil
}

// Exists checks if an artifact exists.
func (s *FileArtifactStore) Exists(ctx context.Context, id string) (bool, error) {
	artifactPath := s.paths.ArtifactPath(id)
	_, err := os.Stat(artifactPath)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("failed to check artifact existence: %w", err)
	}
	return true, nil
}

// FileVersionStore implements VersionStore using the filesystem.
type FileVersionStore struct {
	paths *Paths
}

// NewFileVersionStore creates a new file-based version store.
func NewFileVersionStore(paths *Paths) *FileVersionStore {
	return &FileVersionStore{paths: paths}
}

// SaveVersion persists a version snapshot.
func (s *FileVersionStore) SaveVersion(ctx context.Context, artifactID string, version *models.ArtifactVersion) error {
	if version == nil {
		return fmt.Errorf("version is nil")
	}

	// Ensure versions directory exists
	versionsDir := s.paths.VersionsPath(artifactID)
	if err := os.MkdirAll(versionsDir, 0755); err != nil {
		return fmt.Errorf("failed to create versions directory: %w", err)
	}

	// Write version JSON
	versionPath := s.paths.VersionPath(artifactID, version.Version)
	if err := writeJSON(versionPath, version); err != nil {
		return fmt.Errorf("failed to write version: %w", err)
	}

	return nil
}

// GetVersion retrieves a specific version.
func (s *FileVersionStore) GetVersion(ctx context.Context, artifactID string, versionNum int) (*models.ArtifactVersion, error) {
	versionPath := s.paths.VersionPath(artifactID, versionNum)

	var version models.ArtifactVersion
	if err := readJSON(versionPath, &version); err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("version not found: %s v%d", artifactID, versionNum)
		}
		return nil, fmt.Errorf("failed to read version: %w", err)
	}

	return &version, nil
}

// ListVersions returns all version numbers for an artifact.
func (s *FileVersionStore) ListVersions(ctx context.Context, artifactID string) ([]int, error) {
	versionsDir := s.paths.VersionsPath(artifactID)

	entries, err := os.ReadDir(versionsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []int{}, nil
		}
		return nil, fmt.Errorf("failed to read versions directory: %w", err)
	}

	versions := make([]int, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			var v int
			if _, err := fmt.Sscanf(entry.Name(), "%d.json", &v); err == nil {
				versions = append(versions, v)
			}
		}
	}

	return versions, nil
}

// GetLatestVersion returns the most recent version number.
func (s *FileVersionStore) GetLatestVersion(ctx context.Context, artifactID string) (int, error) {
	versions, err := s.ListVersions(ctx, artifactID)
	if err != nil {
		return 0, err
	}

	if len(versions) == 0 {
		return 0, nil
	}

	max := versions[0]
	for _, v := range versions[1:] {
		if v > max {
			max = v
		}
	}

	return max, nil
}
