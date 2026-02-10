package storage

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/docforge/research/src/models"
)

// DocumentStore defines storage operations for PR/FAQ documents.
type DocumentStore interface {
	// Save persists a PR/FAQ document to storage.
	Save(ctx context.Context, doc *models.PRFAQDocument) error

	// Get retrieves a PR/FAQ document by ID.
	Get(ctx context.Context, id string) (*models.PRFAQDocument, error)

	// Delete removes a PR/FAQ document from storage.
	Delete(ctx context.Context, id string) error

	// List returns all document IDs in storage.
	List(ctx context.Context) ([]string, error)

	// Exists checks if a document exists.
	Exists(ctx context.Context, id string) (bool, error)

	// FindBySession returns the document for a given session ID.
	FindBySession(ctx context.Context, sessionID string) (*models.PRFAQDocument, error)
}

// FileDocumentStore implements DocumentStore using the filesystem.
type FileDocumentStore struct {
	paths *Paths
}

// NewFileDocumentStore creates a new file-based document store.
func NewFileDocumentStore(paths *Paths) *FileDocumentStore {
	return &FileDocumentStore{paths: paths}
}

// Save persists a PR/FAQ document to storage.
func (s *FileDocumentStore) Save(ctx context.Context, doc *models.PRFAQDocument) error {
	if doc == nil {
		return fmt.Errorf("document is nil")
	}

	// Note: We don't call Validate() here because the document may be incomplete
	// during the workflow (e.g., missing sections or FAQs). Validation is done
	// at the service layer when the document is considered complete.

	// Ensure documents directory exists
	if err := os.MkdirAll(s.paths.Documents, 0755); err != nil {
		return fmt.Errorf("failed to create documents directory: %w", err)
	}

	// Write document JSON
	docPath := s.paths.DocumentPath(doc.ID)
	if err := writeJSON(docPath, doc); err != nil {
		return fmt.Errorf("failed to write document: %w", err)
	}

	return nil
}

// Get retrieves a PR/FAQ document by ID.
func (s *FileDocumentStore) Get(ctx context.Context, id string) (*models.PRFAQDocument, error) {
	docPath := s.paths.DocumentPath(id)

	var doc models.PRFAQDocument
	if err := readJSON(docPath, &doc); err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("document not found: %s", id)
		}
		return nil, fmt.Errorf("failed to read document: %w", err)
	}

	return &doc, nil
}

// Delete removes a PR/FAQ document from storage.
func (s *FileDocumentStore) Delete(ctx context.Context, id string) error {
	docPath := s.paths.DocumentPath(id)

	if err := os.Remove(docPath); err != nil {
		if os.IsNotExist(err) {
			return nil // Already deleted
		}
		return fmt.Errorf("failed to delete document: %w", err)
	}

	return nil
}

// List returns all document IDs in storage.
func (s *FileDocumentStore) List(ctx context.Context) ([]string, error) {
	entries, err := os.ReadDir(s.paths.Documents)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("failed to read documents directory: %w", err)
	}

	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".json") {
			id := strings.TrimSuffix(entry.Name(), ".json")
			ids = append(ids, id)
		}
	}

	sort.Strings(ids)
	return ids, nil
}

// Exists checks if a document exists.
func (s *FileDocumentStore) Exists(ctx context.Context, id string) (bool, error) {
	docPath := s.paths.DocumentPath(id)
	_, err := os.Stat(docPath)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("failed to check document existence: %w", err)
	}
	return true, nil
}

// FindBySession returns the document for a given session ID.
func (s *FileDocumentStore) FindBySession(ctx context.Context, sessionID string) (*models.PRFAQDocument, error) {
	ids, err := s.List(ctx)
	if err != nil {
		return nil, err
	}

	for _, id := range ids {
		doc, err := s.Get(ctx, id)
		if err != nil {
			continue // Skip documents that fail to load
		}
		if doc.SessionID == sessionID {
			return doc, nil
		}
	}

	return nil, fmt.Errorf("no document found for session: %s", sessionID)
}
