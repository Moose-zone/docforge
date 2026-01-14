package models

import "time"

// ConsistencyReport represents the analysis of document-to-research alignment.
type ConsistencyReport struct {
	// ID is the report identifier (format: conrpt-<uuid8>).
	ID string `json:"id"`
	// DocumentPath is the path to the analyzed document.
	DocumentPath string `json:"documentPath"`
	// CheckedAt is when the analysis was performed.
	CheckedAt time.Time `json:"checkedAt"`
	// OverallScore is the overall consistency score (0.0-1.0).
	OverallScore float64 `json:"overallScore"`
	// Sections is the per-section analysis.
	Sections []SectionConsistency `json:"sections"`
	// LLMProvider is the name of the LLM provider used.
	LLMProvider string `json:"llmProvider"`
	// ModelUsed is the specific model used for analysis.
	ModelUsed string `json:"modelUsed"`
}

// GetSection returns a section by reference, or nil if not found.
func (r *ConsistencyReport) GetSection(ref string) *SectionConsistency {
	for i := range r.Sections {
		if r.Sections[i].SectionRef == ref {
			return &r.Sections[i]
		}
	}
	return nil
}

// ConsistentSections returns the number of consistent sections.
func (r *ConsistencyReport) ConsistentSections() int {
	count := 0
	for _, s := range r.Sections {
		if s.IsConsistent() {
			count++
		}
	}
	return count
}

// UncoveredSections returns the number of uncovered sections.
func (r *ConsistencyReport) UncoveredSections() int {
	count := 0
	for _, s := range r.Sections {
		if s.IsUncovered() {
			count++
		}
	}
	return count
}

// SectionsWithIssues returns the number of sections with issues.
func (r *ConsistencyReport) SectionsWithIssues() int {
	count := 0
	for _, s := range r.Sections {
		if s.HasIssues() {
			count++
		}
	}
	return count
}

// TotalIssues returns the total number of issues across all sections.
func (r *ConsistencyReport) TotalIssues() int {
	count := 0
	for _, s := range r.Sections {
		count += len(s.Issues)
	}
	return count
}
