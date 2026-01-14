package models

// SectionConsistency represents the per-section consistency analysis.
type SectionConsistency struct {
	// SectionRef is the section heading reference (e.g., "## Architecture").
	SectionRef string `json:"sectionRef"`
	// LinkedArtifacts is the list of artifact IDs linked to this section.
	LinkedArtifacts []string `json:"linkedArtifacts"`
	// LinkedArtifactDetails contains details about linked artifacts including quality scores.
	LinkedArtifactDetails []LinkedArtifactInfo `json:"linkedArtifactDetails,omitempty"`
	// ConsistencyScore is the section's consistency score (0.0-1.0).
	ConsistencyScore float64 `json:"consistencyScore"`
	// Issues is the list of detected consistency issues.
	Issues []ConsistencyIssue `json:"issues"`
	// Status is the overall section status.
	Status ConsistencyStatus `json:"status"`
}

// HasIssues returns true if the section has any issues.
func (s *SectionConsistency) HasIssues() bool {
	return len(s.Issues) > 0
}

// IsConsistent returns true if the section is fully consistent.
func (s *SectionConsistency) IsConsistent() bool {
	return s.Status == ConsistencyStatusConsistent
}

// IsUncovered returns true if the section has no linked research.
func (s *SectionConsistency) IsUncovered() bool {
	return s.Status == ConsistencyStatusUncovered
}
