package models

import (
	"errors"
	"time"
)

// ArtifactVersion represents a historical snapshot of an artifact.
type ArtifactVersion struct {
	ArtifactID    string          `json:"artifactId"`
	Version       int             `json:"version"`
	Title         string          `json:"title"`
	Content       string          `json:"content"`
	Confidence    ConfidenceLevel `json:"confidence"`
	Tags          []string        `json:"tags"`
	ChangeReason  string          `json:"changeReason,omitempty"`
	CreatedAt     time.Time       `json:"createdAt"`
	ParentVersion *int            `json:"parentVersion,omitempty"`
}

// Validate checks if the artifact version is valid.
func (v *ArtifactVersion) Validate() error {
	if v.ArtifactID == "" {
		return errors.New("artifact ID is required")
	}

	if v.Version < 1 {
		return errors.New("version must be at least 1")
	}

	if v.CreatedAt.IsZero() {
		return errors.New("created timestamp is required")
	}

	// Parent version must be version - 1 (or nil for v1)
	if v.Version == 1 && v.ParentVersion != nil {
		return errors.New("version 1 should not have a parent version")
	}

	if v.Version > 1 {
		if v.ParentVersion == nil {
			return errors.New("versions > 1 must have a parent version")
		}
		if *v.ParentVersion != v.Version-1 {
			return errors.New("parent version must be version - 1")
		}
	}

	return nil
}

// NewArtifactVersion creates a new version snapshot from an artifact.
func NewArtifactVersion(artifact *Artifact, changeReason string) *ArtifactVersion {
	v := &ArtifactVersion{
		ArtifactID:   artifact.ID,
		Version:      artifact.Version,
		Title:        artifact.Title,
		Content:      artifact.Content,
		Confidence:   artifact.Confidence,
		Tags:         artifact.Tags,
		ChangeReason: changeReason,
		CreatedAt:    artifact.ModifiedAt,
	}

	if artifact.Version > 1 {
		parent := artifact.Version - 1
		v.ParentVersion = &parent
	}

	return v
}
