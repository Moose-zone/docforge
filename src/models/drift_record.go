package models

import "time"

// DriftRecord tracks artifact-to-document drift.
type DriftRecord struct {
	// LinkID is the ID of the document-artifact link.
	LinkID string `json:"linkId"`
	// ArtifactID is the research artifact ID.
	ArtifactID string `json:"artifactId"`
	// ArtifactVersion is the version when drift was detected.
	ArtifactVersion int `json:"artifactVersion"`
	// DocumentPath is the path to the affected document.
	DocumentPath string `json:"documentPath"`
	// SectionRef is the affected section heading.
	SectionRef string `json:"sectionRef"`
	// DetectedAt is when the drift was detected.
	DetectedAt time.Time `json:"detectedAt"`
	// AcknowledgedAt is when the user acknowledged the drift (nil if not acknowledged).
	AcknowledgedAt *time.Time `json:"acknowledgedAt,omitempty"`
	// AcknowledgedBy is the user who acknowledged the drift (empty if not acknowledged).
	AcknowledgedBy string `json:"acknowledgedBy,omitempty"`
}

// IsAcknowledged returns true if the drift has been acknowledged.
func (d *DriftRecord) IsAcknowledged() bool {
	return d.AcknowledgedAt != nil
}

// Age returns the duration since drift was detected.
func (d *DriftRecord) Age() time.Duration {
	return time.Since(d.DetectedAt)
}

// Acknowledge marks the drift as acknowledged.
func (d *DriftRecord) Acknowledge(by string) {
	now := time.Now()
	d.AcknowledgedAt = &now
	d.AcknowledgedBy = by
}

// DriftRecords represents the collection of drift records.
type DriftRecords struct {
	Records []DriftRecord `json:"records"`
}

// GetUnacknowledged returns only unacknowledged drift records.
func (dr *DriftRecords) GetUnacknowledged() []DriftRecord {
	var unack []DriftRecord
	for _, r := range dr.Records {
		if !r.IsAcknowledged() {
			unack = append(unack, r)
		}
	}
	return unack
}

// GetByDocument returns drift records for a specific document.
func (dr *DriftRecords) GetByDocument(path string) []DriftRecord {
	var matches []DriftRecord
	for _, r := range dr.Records {
		if r.DocumentPath == path {
			matches = append(matches, r)
		}
	}
	return matches
}

// GetByArtifact returns drift records for a specific artifact.
func (dr *DriftRecords) GetByArtifact(artifactID string) []DriftRecord {
	var matches []DriftRecord
	for _, r := range dr.Records {
		if r.ArtifactID == artifactID {
			matches = append(matches, r)
		}
	}
	return matches
}

// FindByLinkID returns a drift record by link ID, or nil if not found.
func (dr *DriftRecords) FindByLinkID(linkID string) *DriftRecord {
	for i := range dr.Records {
		if dr.Records[i].LinkID == linkID {
			return &dr.Records[i]
		}
	}
	return nil
}

// Add adds a new drift record.
func (dr *DriftRecords) Add(record DriftRecord) {
	dr.Records = append(dr.Records, record)
}

// UnacknowledgedCount returns the number of unacknowledged drift records.
func (dr *DriftRecords) UnacknowledgedCount() int {
	count := 0
	for _, r := range dr.Records {
		if !r.IsAcknowledged() {
			count++
		}
	}
	return count
}

// AcknowledgedCount returns the number of acknowledged drift records.
func (dr *DriftRecords) AcknowledgedCount() int {
	count := 0
	for _, r := range dr.Records {
		if r.IsAcknowledged() {
			count++
		}
	}
	return count
}
