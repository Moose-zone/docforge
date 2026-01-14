package models

import (
	"errors"
	"regexp"
	"time"
)

var artifactIDPattern = regexp.MustCompile(`^art-[a-f0-9]{8}$`)

// Artifact represents a research artifact with full metadata.
type Artifact struct {
	ID            string          `json:"id"`
	Title         string          `json:"title"`
	Content       string          `json:"content"`
	ContentStatus ContentStatus   `json:"contentStatus"`
	SourceRef     SourceReference `json:"sourceRef"`
	RetrievalDate time.Time       `json:"retrievalDate"`
	Confidence    ConfidenceLevel `json:"confidence"`
	Tags          []string        `json:"tags"`
	Version       int             `json:"version"`
	CreatedAt     time.Time       `json:"createdAt"`
	ModifiedAt    time.Time       `json:"modifiedAt"`
	DeletedAt     *time.Time      `json:"deletedAt,omitempty"`
}

// Validate checks if the artifact is valid.
func (a *Artifact) Validate() error {
	if a.ID == "" {
		return errors.New("artifact ID is required")
	}

	if !artifactIDPattern.MatchString(a.ID) {
		return errors.New("artifact ID must match pattern art-<8 hex chars>")
	}

	if a.Title == "" {
		return errors.New("title is required")
	}

	if len(a.Title) > 500 {
		return errors.New("title must be 500 characters or less")
	}

	if !a.ContentStatus.IsValid() {
		return errors.New("invalid content status")
	}

	// Content required when status is complete
	if a.ContentStatus == ContentStatusComplete && a.Content == "" {
		return errors.New("content required when status is complete")
	}

	if err := a.SourceRef.Validate(); err != nil {
		return err
	}

	if !a.Confidence.IsValid() {
		return errors.New("invalid confidence level")
	}

	if a.Version < 1 {
		return errors.New("version must be at least 1")
	}

	if a.CreatedAt.IsZero() {
		return errors.New("created timestamp is required")
	}

	if a.ModifiedAt.IsZero() {
		return errors.New("modified timestamp is required")
	}

	// DeletedAt should only be set when status is deleted
	if a.ContentStatus == ContentStatusDeleted && a.DeletedAt == nil {
		return errors.New("deleted timestamp required when status is deleted")
	}

	if a.ContentStatus != ContentStatusDeleted && a.DeletedAt != nil {
		return errors.New("deleted timestamp should only be set when status is deleted")
	}

	return nil
}

// IsDeleted returns true if the artifact has been soft-deleted.
func (a *Artifact) IsDeleted() bool {
	return a.ContentStatus == ContentStatusDeleted
}

// IsPending returns true if the artifact is waiting for content fetch.
func (a *Artifact) IsPending() bool {
	return a.ContentStatus == ContentStatusPending
}

// NewArtifact creates a new artifact with default values.
func NewArtifact(id, title string, sourceRef SourceReference) *Artifact {
	now := time.Now()
	return &Artifact{
		ID:            id,
		Title:         title,
		ContentStatus: ContentStatusPending,
		SourceRef:     sourceRef,
		RetrievalDate: now,
		Confidence:    ConfidenceMedium,
		Tags:          []string{},
		Version:       1,
		CreatedAt:     now,
		ModifiedAt:    now,
	}
}
