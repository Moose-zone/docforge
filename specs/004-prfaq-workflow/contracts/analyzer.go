// Package contracts defines the service interfaces for the PR/FAQ workflow.
// This file contains the prompt analysis contracts.
package contracts

import (
	"context"
)

// PromptAnalyzer extracts research topics from a writing prompt.
type PromptAnalyzer interface {
	// Analyze parses the writing prompt and identifies topics requiring research.
	// Returns structured topics with suggested search queries.
	// Fulfills FR-002 (analyze prompt for research topics).
	Analyze(ctx context.Context, promptText string) (*AnalysisResult, error)
}

// AnalysisResult contains the extracted information from prompt analysis.
type AnalysisResult struct {
	// Topics are the identified research areas, prioritized by importance.
	Topics []ResearchTopic

	// ProductName is the extracted or inferred product/feature name.
	ProductName string

	// TargetAudience is the identified target customer segment.
	TargetAudience string

	// ProblemStatement is the core problem being addressed.
	ProblemStatement string

	// KeyBenefits are the main value propositions identified.
	KeyBenefits []string
}

// ResearchTopic represents a topic requiring research support.
type ResearchTopic struct {
	// Topic is the research area (e.g., "market size", "competitive landscape").
	Topic string

	// Queries are the suggested web search queries.
	Queries []string

	// Priority indicates importance (1 = highest).
	Priority int

	// Rationale explains why this topic needs research.
	Rationale string
}
