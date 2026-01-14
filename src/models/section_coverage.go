package models

// SectionCoverage represents coverage details for a single document section.
type SectionCoverage struct {
	// SectionRef is the section heading reference.
	SectionRef string `json:"sectionRef"`
	// Depth is the heading depth (1-6).
	Depth int `json:"depth"`
	// IsCovered indicates whether the section has research coverage.
	IsCovered bool `json:"isCovered"`
	// CoverageSource indicates how coverage was determined.
	CoverageSource CoverageSource `json:"coverageSource"`
	// LinkedArtifactCount is the number of directly linked artifacts.
	LinkedArtifactCount int `json:"linkedArtifactCount"`
	// LinkedArtifacts contains details about the linked artifacts including quality scores.
	LinkedArtifacts []LinkedArtifactInfo `json:"linkedArtifacts,omitempty"`
}

// LinkedArtifactInfo contains basic info about a linked artifact including quality score.
type LinkedArtifactInfo struct {
	// ArtifactID is the artifact identifier.
	ArtifactID string `json:"artifactId"`
	// Title is the artifact title.
	Title string `json:"title"`
	// QualityScore is the artifact's quality score (nil if not assessed).
	QualityScore *float64 `json:"qualityScore,omitempty"`
	// Confidence is the source confidence level.
	Confidence ConfidenceLevel `json:"confidence"`
}

// HasDirectCoverage returns true if the section has its own linked artifacts.
func (s *SectionCoverage) HasDirectCoverage() bool {
	return s.CoverageSource == CoverageSourceDirect
}

// HasInheritedCoverage returns true if coverage is inherited from parent.
func (s *SectionCoverage) HasInheritedCoverage() bool {
	return s.CoverageSource == CoverageSourceInherited
}

// IsUncovered returns true if the section has no coverage.
func (s *SectionCoverage) IsUncovered() bool {
	return s.CoverageSource == CoverageSourceNone || !s.IsCovered
}
