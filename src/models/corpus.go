package models

import (
	"errors"
	"regexp"
	"time"
)

var corpusIDPattern = regexp.MustCompile(`^corpus-[a-f0-9]{8}$`)

// ResearchCorpus represents a collection of related research artifacts.
type ResearchCorpus struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
	ModifiedAt  time.Time `json:"modifiedAt"`
}

// Validate checks if the research corpus is valid.
func (c *ResearchCorpus) Validate() error {
	if c.ID == "" {
		return errors.New("corpus ID is required")
	}

	if !corpusIDPattern.MatchString(c.ID) {
		return errors.New("corpus ID must match pattern corpus-<8 hex chars>")
	}

	if c.Name == "" {
		return errors.New("name is required")
	}

	if c.CreatedAt.IsZero() {
		return errors.New("created timestamp is required")
	}

	if c.ModifiedAt.IsZero() {
		return errors.New("modified timestamp is required")
	}

	return nil
}

// NewResearchCorpus creates a new research corpus.
func NewResearchCorpus(id, name, description string) *ResearchCorpus {
	now := time.Now()
	return &ResearchCorpus{
		ID:          id,
		Name:        name,
		Description: description,
		CreatedAt:   now,
		ModifiedAt:  now,
	}
}

// CorpusInfo provides summary information about a corpus.
type CorpusInfo struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description,omitempty"`
	ArtifactCount int       `json:"artifactCount"`
	LinkCount     int       `json:"linkCount"`
	CreatedAt     time.Time `json:"createdAt"`
	ModifiedAt    time.Time `json:"modifiedAt"`
}
