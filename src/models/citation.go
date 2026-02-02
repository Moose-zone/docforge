// Package models defines the domain entities for the research library.
package models

import (
	"errors"
	"strings"
)

// Citation represents a citation entry linking document claims to research.
// ID pattern: cit-<8 hex chars>
type Citation struct {
	ID            string         `json:"id"`                     // cit-xxxxxxxx
	ArtifactID    string         `json:"artifactId"`             // art-xxxxxxxx
	ArtifactTitle string         `json:"artifactTitle"`          // Title of the cited artifact
	SourceURL     string         `json:"sourceUrl,omitempty"`    // Original source URL
	QualityScore  *float64       `json:"qualityScore,omitempty"` // From 003-quality-score (0.0-1.0)
	Sections      []PRFAQSection `json:"sections"`               // Sections citing this artifact
	ClaimIDs      []string       `json:"claimIds"`               // Claims this artifact supports
	Order         int            `json:"order"`                  // Display order in citations
}

// Validate checks if the Citation is valid.
func (c *Citation) Validate() error {
	if c.ID == "" {
		return errors.New("citation ID is required")
	}
	if !strings.HasPrefix(c.ID, CitationIDPrefix) {
		return errors.New("citation ID must start with 'cit-'")
	}
	if c.ArtifactID == "" {
		return errors.New("artifact ID is required")
	}
	if !strings.HasPrefix(c.ArtifactID, ArtifactIDPrefix) {
		return errors.New("artifact ID must start with 'art-'")
	}
	if c.ArtifactTitle == "" {
		return errors.New("artifact title is required")
	}
	if c.QualityScore != nil && (*c.QualityScore < 0 || *c.QualityScore > 1) {
		return errors.New("quality score must be between 0.0 and 1.0")
	}
	for _, section := range c.Sections {
		if !section.IsValid() {
			return errors.New("invalid section in citation: " + string(section))
		}
	}
	return nil
}

// NewCitation creates a new Citation with generated ID.
func NewCitation(artifactID, artifactTitle string, order int) (*Citation, error) {
	id, err := GenerateCitationID()
	if err != nil {
		return nil, err
	}

	citation := &Citation{
		ID:            id,
		ArtifactID:    artifactID,
		ArtifactTitle: artifactTitle,
		Sections:      []PRFAQSection{},
		ClaimIDs:      []string{},
		Order:         order,
	}

	if err := citation.Validate(); err != nil {
		return nil, err
	}

	return citation, nil
}

// SetQualityScore sets the quality score for the citation.
func (c *Citation) SetQualityScore(score float64) error {
	if score < 0 || score > 1 {
		return errors.New("quality score must be between 0.0 and 1.0")
	}
	c.QualityScore = &score
	return nil
}

// AddSection adds a section that cites this artifact.
func (c *Citation) AddSection(section PRFAQSection) {
	// Avoid duplicates
	for _, s := range c.Sections {
		if s == section {
			return
		}
	}
	c.Sections = append(c.Sections, section)
}

// AddClaim adds a claim ID that this artifact supports.
func (c *Citation) AddClaim(claimID string) {
	// Avoid duplicates
	for _, id := range c.ClaimIDs {
		if id == claimID {
			return
		}
	}
	c.ClaimIDs = append(c.ClaimIDs, claimID)
}

// SetSourceURL sets the source URL for the citation.
func (c *Citation) SetSourceURL(url string) {
	c.SourceURL = url
}
