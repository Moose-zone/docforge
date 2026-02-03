package storage

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/docforge/research/src/models"
)

// SessionStore defines storage operations for workflow sessions.
type SessionStore interface {
	// Save persists a workflow session to storage.
	Save(ctx context.Context, session *models.WorkflowSession) error

	// Get retrieves a workflow session by ID.
	Get(ctx context.Context, id string) (*models.WorkflowSession, error)

	// Delete removes a workflow session from storage.
	Delete(ctx context.Context, id string) error

	// List returns all session IDs in storage.
	List(ctx context.Context) ([]string, error)

	// Exists checks if a session exists.
	Exists(ctx context.Context, id string) (bool, error)

	// FindByStage returns all sessions in a given workflow stage.
	FindByStage(ctx context.Context, stage models.WorkflowStage) ([]*models.WorkflowSession, error)

	// FindCompleted returns all completed sessions (success or failure).
	FindCompleted(ctx context.Context) ([]*models.WorkflowSession, error)

	// FindActive returns all in-progress sessions.
	FindActive(ctx context.Context) ([]*models.WorkflowSession, error)
}

// FileSessionStore implements SessionStore using the filesystem.
type FileSessionStore struct {
	paths *Paths
}

// NewFileSessionStore creates a new file-based session store.
func NewFileSessionStore(paths *Paths) *FileSessionStore {
	return &FileSessionStore{paths: paths}
}

// Save persists a workflow session to storage.
func (s *FileSessionStore) Save(ctx context.Context, session *models.WorkflowSession) error {
	if session == nil {
		return fmt.Errorf("session is nil")
	}

	if err := session.Validate(); err != nil {
		return fmt.Errorf("invalid session: %w", err)
	}

	// Ensure sessions directory exists
	if err := os.MkdirAll(s.paths.Sessions, 0755); err != nil {
		return fmt.Errorf("failed to create sessions directory: %w", err)
	}

	// Write session JSON
	sessionPath := s.paths.SessionPath(session.ID)
	if err := writeJSON(sessionPath, session); err != nil {
		return fmt.Errorf("failed to write session: %w", err)
	}

	return nil
}

// Get retrieves a workflow session by ID.
func (s *FileSessionStore) Get(ctx context.Context, id string) (*models.WorkflowSession, error) {
	sessionPath := s.paths.SessionPath(id)

	var session models.WorkflowSession
	if err := readJSON(sessionPath, &session); err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("session not found: %s", id)
		}
		return nil, fmt.Errorf("failed to read session: %w", err)
	}

	return &session, nil
}

// Delete removes a workflow session from storage.
func (s *FileSessionStore) Delete(ctx context.Context, id string) error {
	sessionPath := s.paths.SessionPath(id)

	if err := os.Remove(sessionPath); err != nil {
		if os.IsNotExist(err) {
			return nil // Already deleted
		}
		return fmt.Errorf("failed to delete session: %w", err)
	}

	return nil
}

// List returns all session IDs in storage.
func (s *FileSessionStore) List(ctx context.Context) ([]string, error) {
	entries, err := os.ReadDir(s.paths.Sessions)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("failed to read sessions directory: %w", err)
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

// Exists checks if a session exists.
func (s *FileSessionStore) Exists(ctx context.Context, id string) (bool, error) {
	sessionPath := s.paths.SessionPath(id)
	_, err := os.Stat(sessionPath)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("failed to check session existence: %w", err)
	}
	return true, nil
}

// FindByStage returns all sessions in a given workflow stage.
func (s *FileSessionStore) FindByStage(ctx context.Context, stage models.WorkflowStage) ([]*models.WorkflowSession, error) {
	ids, err := s.List(ctx)
	if err != nil {
		return nil, err
	}

	var sessions []*models.WorkflowSession
	for _, id := range ids {
		session, err := s.Get(ctx, id)
		if err != nil {
			continue // Skip sessions that fail to load
		}
		if session.Stage == stage {
			sessions = append(sessions, session)
		}
	}

	return sessions, nil
}

// FindCompleted returns all completed sessions (success or failure).
func (s *FileSessionStore) FindCompleted(ctx context.Context) ([]*models.WorkflowSession, error) {
	ids, err := s.List(ctx)
	if err != nil {
		return nil, err
	}

	var sessions []*models.WorkflowSession
	for _, id := range ids {
		session, err := s.Get(ctx, id)
		if err != nil {
			continue // Skip sessions that fail to load
		}
		if session.IsComplete() {
			sessions = append(sessions, session)
		}
	}

	return sessions, nil
}

// FindActive returns all in-progress sessions.
func (s *FileSessionStore) FindActive(ctx context.Context) ([]*models.WorkflowSession, error) {
	ids, err := s.List(ctx)
	if err != nil {
		return nil, err
	}

	var sessions []*models.WorkflowSession
	for _, id := range ids {
		session, err := s.Get(ctx, id)
		if err != nil {
			continue // Skip sessions that fail to load
		}
		if !session.IsComplete() {
			sessions = append(sessions, session)
		}
	}

	return sessions, nil
}
