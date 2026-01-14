package storage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/docforge/research/src/models"
)

// FileLinkStore implements LinkStore using the filesystem.
type FileLinkStore struct {
	paths *Paths
}

// NewFileLinkStore creates a new file-based link store.
func NewFileLinkStore(paths *Paths) *FileLinkStore {
	return &FileLinkStore{paths: paths}
}

// SaveLink persists a document link.
func (s *FileLinkStore) SaveLink(ctx context.Context, link *models.DocumentLink) error {
	if link == nil {
		return fmt.Errorf("link is nil")
	}

	if err := link.Validate(); err != nil {
		return fmt.Errorf("invalid link: %w", err)
	}

	linkPath := s.paths.LinkPath(link.ID)
	if err := writeJSON(linkPath, link); err != nil {
		return fmt.Errorf("failed to write link: %w", err)
	}

	return nil
}

// GetLink retrieves a link by ID.
func (s *FileLinkStore) GetLink(ctx context.Context, id string) (*models.DocumentLink, error) {
	linkPath := s.paths.LinkPath(id)

	var link models.DocumentLink
	if err := readJSON(linkPath, &link); err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("link not found: %s", id)
		}
		return nil, fmt.Errorf("failed to read link: %w", err)
	}

	return &link, nil
}

// DeleteLink removes a link from storage.
func (s *FileLinkStore) DeleteLink(ctx context.Context, id string) error {
	linkPath := s.paths.LinkPath(id)

	if err := os.Remove(linkPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete link: %w", err)
	}

	return nil
}

// FindByArtifact returns all links for an artifact.
func (s *FileLinkStore) FindByArtifact(ctx context.Context, artifactID string) ([]*models.DocumentLink, error) {
	return s.findLinks(ctx, func(link *models.DocumentLink) bool {
		return link.ArtifactID == artifactID
	})
}

// FindByDocument returns all links for a document.
func (s *FileLinkStore) FindByDocument(ctx context.Context, documentID string) ([]*models.DocumentLink, error) {
	return s.findLinks(ctx, func(link *models.DocumentLink) bool {
		return link.DocumentID == documentID
	})
}

// findLinks returns all links matching the filter.
func (s *FileLinkStore) findLinks(ctx context.Context, filter func(*models.DocumentLink) bool) ([]*models.DocumentLink, error) {
	entries, err := os.ReadDir(s.paths.Links)
	if err != nil {
		if os.IsNotExist(err) {
			return []*models.DocumentLink{}, nil
		}
		return nil, fmt.Errorf("failed to read links directory: %w", err)
	}

	var links []*models.DocumentLink
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		linkPath := filepath.Join(s.paths.Links, entry.Name())
		var link models.DocumentLink
		if err := readJSON(linkPath, &link); err != nil {
			continue // Skip invalid files
		}

		if filter(&link) {
			links = append(links, &link)
		}
	}

	return links, nil
}

// ListLinks returns all link IDs.
func (s *FileLinkStore) ListLinks(ctx context.Context) ([]string, error) {
	entries, err := os.ReadDir(s.paths.Links)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("failed to read links directory: %w", err)
	}

	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".json") {
			id := strings.TrimSuffix(entry.Name(), ".json")
			ids = append(ids, id)
		}
	}

	return ids, nil
}
