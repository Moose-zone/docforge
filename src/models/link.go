package models

import (
	"errors"
	"regexp"
	"time"
)

var linkIDPattern = regexp.MustCompile(`^lnk-[a-f0-9]{8}$`)

// DocumentLink connects an artifact to a document section.
type DocumentLink struct {
	ID              string    `json:"id"`
	ArtifactID      string    `json:"artifactId"`
	DocumentID      string    `json:"documentId"`
	DocumentSection string    `json:"documentSection,omitempty"`
	LinkType        LinkType  `json:"linkType"`
	ArtifactVersion int       `json:"artifactVersion"`
	LinkedAt        time.Time `json:"linkedAt"`
	Notes           string    `json:"notes,omitempty"`
	HasDrift        bool      `json:"hasDrift"`
	SourceDeleted   bool      `json:"sourceDeleted"`
}

// Validate checks if the document link is valid.
func (l *DocumentLink) Validate() error {
	if l.ID == "" {
		return errors.New("link ID is required")
	}

	if !linkIDPattern.MatchString(l.ID) {
		return errors.New("link ID must match pattern lnk-<8 hex chars>")
	}

	if l.ArtifactID == "" {
		return errors.New("artifact ID is required")
	}

	if !artifactIDPattern.MatchString(l.ArtifactID) {
		return errors.New("artifact ID must match pattern art-<8 hex chars>")
	}

	if l.DocumentID == "" {
		return errors.New("document ID is required")
	}

	if !l.LinkType.IsValid() {
		return errors.New("invalid link type")
	}

	if l.LinkedAt.IsZero() {
		return errors.New("linked timestamp is required")
	}

	return nil
}

// NewDocumentLink creates a new document link.
func NewDocumentLink(id, artifactID, documentID, section string, linkType LinkType, artifactVersion int) *DocumentLink {
	return &DocumentLink{
		ID:              id,
		ArtifactID:      artifactID,
		DocumentID:      documentID,
		DocumentSection: section,
		LinkType:        linkType,
		ArtifactVersion: artifactVersion,
		LinkedAt:        time.Now(),
	}
}
