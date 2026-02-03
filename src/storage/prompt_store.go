package storage

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/docforge/research/src/models"
)

// PromptStore defines storage operations for writing prompts.
type PromptStore interface {
	// Save persists a writing prompt to storage.
	Save(ctx context.Context, prompt *models.WritingPrompt) error

	// Get retrieves a writing prompt by ID.
	Get(ctx context.Context, id string) (*models.WritingPrompt, error)

	// Delete removes a writing prompt from storage.
	Delete(ctx context.Context, id string) error

	// List returns all prompt IDs in storage.
	List(ctx context.Context) ([]string, error)

	// Exists checks if a prompt exists.
	Exists(ctx context.Context, id string) (bool, error)
}

// FilePromptStore implements PromptStore using the filesystem.
type FilePromptStore struct {
	paths *Paths
}

// NewFilePromptStore creates a new file-based prompt store.
func NewFilePromptStore(paths *Paths) *FilePromptStore {
	return &FilePromptStore{paths: paths}
}

// Save persists a writing prompt to storage.
func (s *FilePromptStore) Save(ctx context.Context, prompt *models.WritingPrompt) error {
	if prompt == nil {
		return fmt.Errorf("prompt is nil")
	}

	if err := prompt.Validate(); err != nil {
		return fmt.Errorf("invalid prompt: %w", err)
	}

	// Ensure prompts directory exists
	if err := os.MkdirAll(s.paths.Prompts, 0755); err != nil {
		return fmt.Errorf("failed to create prompts directory: %w", err)
	}

	// Write prompt JSON
	promptPath := s.paths.PromptPath(prompt.ID)
	if err := writeJSON(promptPath, prompt); err != nil {
		return fmt.Errorf("failed to write prompt: %w", err)
	}

	return nil
}

// Get retrieves a writing prompt by ID.
func (s *FilePromptStore) Get(ctx context.Context, id string) (*models.WritingPrompt, error) {
	promptPath := s.paths.PromptPath(id)

	var prompt models.WritingPrompt
	if err := readJSON(promptPath, &prompt); err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("prompt not found: %s", id)
		}
		return nil, fmt.Errorf("failed to read prompt: %w", err)
	}

	return &prompt, nil
}

// Delete removes a writing prompt from storage.
func (s *FilePromptStore) Delete(ctx context.Context, id string) error {
	promptPath := s.paths.PromptPath(id)

	if err := os.Remove(promptPath); err != nil {
		if os.IsNotExist(err) {
			return nil // Already deleted
		}
		return fmt.Errorf("failed to delete prompt: %w", err)
	}

	return nil
}

// List returns all prompt IDs in storage.
func (s *FilePromptStore) List(ctx context.Context) ([]string, error) {
	entries, err := os.ReadDir(s.paths.Prompts)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("failed to read prompts directory: %w", err)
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

// Exists checks if a prompt exists.
func (s *FilePromptStore) Exists(ctx context.Context, id string) (bool, error) {
	promptPath := s.paths.PromptPath(id)
	_, err := os.Stat(promptPath)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("failed to check prompt existence: %w", err)
	}
	return true, nil
}
