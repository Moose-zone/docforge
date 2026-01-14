package models

// ConsistencyIssue represents a specific consistency problem found between
// a document section and its linked research.
type ConsistencyIssue struct {
	// Type is the category of inconsistency (contradiction, outdated, unsupported, conflict).
	Type IssueType `json:"type"`
	// Severity is the severity level of this issue.
	Severity Severity `json:"severity"`
	// DocumentExcerpt is the relevant text from the document.
	DocumentExcerpt string `json:"documentExcerpt"`
	// ResearchExcerpt is the relevant text from the research artifact.
	ResearchExcerpt string `json:"researchExcerpt"`
	// Explanation is the LLM-generated explanation of the issue.
	Explanation string `json:"explanation"`
	// ArtifactID is the ID of the related research artifact.
	ArtifactID string `json:"artifactId"`
}
