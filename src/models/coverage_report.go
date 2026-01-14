package models

import "time"

// CoverageReport represents research coverage analysis for a document.
type CoverageReport struct {
	// ID is the report identifier (format: covrpt-<uuid8>).
	ID string `json:"id"`
	// DocumentPath is the path to the document.
	DocumentPath string `json:"documentPath"`
	// GeneratedAt is when the report was generated.
	GeneratedAt time.Time `json:"generatedAt"`
	// TotalSections is the total number of sections in the document.
	TotalSections int `json:"totalSections"`
	// CoveredSections is the number of sections with research coverage.
	CoveredSections int `json:"coveredSections"`
	// CoveragePercentage is the percentage covered (0-100).
	CoveragePercentage float64 `json:"coveragePercentage"`
	// Threshold is the configured coverage threshold (optional).
	Threshold *float64 `json:"threshold,omitempty"`
	// ThresholdMet indicates whether the threshold is met.
	ThresholdMet bool `json:"thresholdMet"`
	// UncoveredSections is the list of uncovered section references.
	UncoveredSections []string `json:"uncoveredSections"`
	// SectionDetails is the per-section coverage breakdown.
	SectionDetails []SectionCoverage `json:"sectionDetails"`
}

// CalculateCoverage computes coverage metrics from section details.
func (r *CoverageReport) CalculateCoverage() {
	r.TotalSections = len(r.SectionDetails)
	r.CoveredSections = 0
	r.UncoveredSections = nil

	for _, s := range r.SectionDetails {
		if s.IsCovered {
			r.CoveredSections++
		} else {
			r.UncoveredSections = append(r.UncoveredSections, s.SectionRef)
		}
	}

	if r.TotalSections > 0 {
		r.CoveragePercentage = float64(r.CoveredSections) / float64(r.TotalSections) * 100
	} else {
		r.CoveragePercentage = 0
	}

	// Check threshold
	if r.Threshold != nil {
		r.ThresholdMet = r.CoveragePercentage >= *r.Threshold
	} else {
		r.ThresholdMet = true // No threshold means always met
	}
}

// GetSection returns a section by reference, or nil if not found.
func (r *CoverageReport) GetSection(ref string) *SectionCoverage {
	for i := range r.SectionDetails {
		if r.SectionDetails[i].SectionRef == ref {
			return &r.SectionDetails[i]
		}
	}
	return nil
}

// DirectCoverageCount returns the number of sections with direct coverage.
func (r *CoverageReport) DirectCoverageCount() int {
	count := 0
	for _, s := range r.SectionDetails {
		if s.HasDirectCoverage() {
			count++
		}
	}
	return count
}

// InheritedCoverageCount returns the number of sections with inherited coverage.
func (r *CoverageReport) InheritedCoverageCount() int {
	count := 0
	for _, s := range r.SectionDetails {
		if s.HasInheritedCoverage() {
			count++
		}
	}
	return count
}
