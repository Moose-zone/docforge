// Package models defines the domain entities for the research library.
package models

// ContentStatus represents the state of artifact content.
type ContentStatus string

const (
	ContentStatusComplete ContentStatus = "complete" // Content fully captured
	ContentStatusPending  ContentStatus = "pending"  // Content fetch pending/failed
	ContentStatusDeleted  ContentStatus = "deleted"  // Soft deleted
)

// IsValid checks if the content status is a valid value.
func (s ContentStatus) IsValid() bool {
	switch s {
	case ContentStatusComplete, ContentStatusPending, ContentStatusDeleted:
		return true
	}
	return false
}

// ConfidenceLevel represents the user-assigned confidence in the research.
type ConfidenceLevel string

const (
	ConfidenceHigh   ConfidenceLevel = "high"   // Verified from authoritative source
	ConfidenceMedium ConfidenceLevel = "medium" // Reasonable source, not verified
	ConfidenceLow    ConfidenceLevel = "low"    // Uncertain, needs verification
)

// IsValid checks if the confidence level is a valid value.
func (c ConfidenceLevel) IsValid() bool {
	switch c {
	case ConfidenceHigh, ConfidenceMedium, ConfidenceLow:
		return true
	}
	return false
}

// SourceType represents the type of research source.
type SourceType string

const (
	SourceTypeWeb         SourceType = "web"         // Web page/article
	SourceTypeDocument    SourceType = "document"    // PDF, Word doc, etc.
	SourceTypeInterview   SourceType = "interview"   // Person/expert interview
	SourceTypeObservation SourceType = "observation" // Direct observation/notes
)

// IsValid checks if the source type is a valid value.
func (s SourceType) IsValid() bool {
	switch s {
	case SourceTypeWeb, SourceTypeDocument, SourceTypeInterview, SourceTypeObservation:
		return true
	}
	return false
}

// Availability represents the accessibility status of a source.
type Availability string

const (
	AvailabilityAvailable   Availability = "available"   // Source accessible
	AvailabilityUnavailable Availability = "unavailable" // Source not accessible
	AvailabilityUnknown     Availability = "unknown"     // Not checked recently
)

// IsValid checks if the availability is a valid value.
func (a Availability) IsValid() bool {
	switch a {
	case AvailabilityAvailable, AvailabilityUnavailable, AvailabilityUnknown:
		return true
	}
	return false
}

// LinkType represents the relationship between an artifact and a document.
type LinkType string

const (
	LinkTypeSupports    LinkType = "supports"    // Artifact supports document claim
	LinkTypeContradicts LinkType = "contradicts" // Artifact contradicts document claim
	LinkTypeRelated     LinkType = "related"     // General relationship
)

// IsValid checks if the link type is a valid value.
func (l LinkType) IsValid() bool {
	switch l {
	case LinkTypeSupports, LinkTypeContradicts, LinkTypeRelated:
		return true
	}
	return false
}

// =========================================================================
// Document Monitoring Agents Enums (002-document-agents)
// =========================================================================

// Severity represents the severity level of a style violation or consistency issue.
type Severity string

const (
	// SeverityError indicates a must-fix violation.
	SeverityError Severity = "error"
	// SeverityWarning indicates a should-fix violation.
	SeverityWarning Severity = "warning"
	// SeverityInfo indicates an informational finding.
	SeverityInfo Severity = "info"
)

// IsValid checks if the severity is a valid value.
func (s Severity) IsValid() bool {
	switch s {
	case SeverityError, SeverityWarning, SeverityInfo:
		return true
	}
	return false
}

// RuleCategory categorizes style rules by their focus area.
type RuleCategory string

const (
	// RuleCategoryStructural covers heading and section structure rules.
	RuleCategoryStructural RuleCategory = "structural"
	// RuleCategoryFormatting covers list, code block, and formatting rules.
	RuleCategoryFormatting RuleCategory = "formatting"
	// RuleCategoryLinks covers URL and reference validation rules.
	RuleCategoryLinks RuleCategory = "links"
	// RuleCategoryLanguage covers grammar and style rules.
	RuleCategoryLanguage RuleCategory = "language"
)

// IsValid checks if the rule category is a valid value.
func (c RuleCategory) IsValid() bool {
	switch c {
	case RuleCategoryStructural, RuleCategoryFormatting, RuleCategoryLinks, RuleCategoryLanguage:
		return true
	}
	return false
}

// ConsistencyStatus represents the overall consistency status of a document section.
type ConsistencyStatus string

const (
	// ConsistencyStatusConsistent indicates no issues found.
	ConsistencyStatusConsistent ConsistencyStatus = "consistent"
	// ConsistencyStatusWarning indicates minor consistency issues.
	ConsistencyStatusWarning ConsistencyStatus = "warning"
	// ConsistencyStatusInconsistent indicates major consistency problems.
	ConsistencyStatusInconsistent ConsistencyStatus = "inconsistent"
	// ConsistencyStatusUncovered indicates no linked research artifacts.
	ConsistencyStatusUncovered ConsistencyStatus = "uncovered"
)

// IsValid checks if the consistency status is a valid value.
func (s ConsistencyStatus) IsValid() bool {
	switch s {
	case ConsistencyStatusConsistent, ConsistencyStatusWarning, ConsistencyStatusInconsistent, ConsistencyStatusUncovered:
		return true
	}
	return false
}

// IssueType categorizes the type of consistency issue detected.
type IssueType string

const (
	// IssueTypeContradiction indicates a direct conflict between document and research.
	IssueTypeContradiction IssueType = "contradiction"
	// IssueTypeOutdated indicates the research is newer than the document claims.
	IssueTypeOutdated IssueType = "outdated"
	// IssueTypeUnsupported indicates a claim not found in linked research.
	IssueTypeUnsupported IssueType = "unsupported"
	// IssueTypeConflict indicates multiple research sources conflict with each other.
	IssueTypeConflict IssueType = "conflict"
)

// IsValid checks if the issue type is a valid value.
func (t IssueType) IsValid() bool {
	switch t {
	case IssueTypeContradiction, IssueTypeOutdated, IssueTypeUnsupported, IssueTypeConflict:
		return true
	}
	return false
}

// CoverageSource indicates how coverage was determined for a section.
type CoverageSource string

const (
	// CoverageSourceDirect indicates the section has its own linked artifacts.
	CoverageSourceDirect CoverageSource = "direct"
	// CoverageSourceInherited indicates coverage is inherited from a parent section.
	CoverageSourceInherited CoverageSource = "inherited"
	// CoverageSourceNone indicates the section has no coverage.
	CoverageSourceNone CoverageSource = "none"
)

// IsValid checks if the coverage source is a valid value.
func (s CoverageSource) IsValid() bool {
	switch s {
	case CoverageSourceDirect, CoverageSourceInherited, CoverageSourceNone:
		return true
	}
	return false
}
