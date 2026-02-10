// Package contracts defines the service interfaces for the PR/FAQ workflow.
// This file contains the research generation contracts.
package contracts

import (
	"context"

	"github.com/docforge/research/src/models"
)

// ResearchGenerator gathers and creates research artifacts from topics.
type ResearchGenerator interface {
	// Generate executes research for the given topics.
	// Uses web search to gather information, then LLM synthesis to create artifacts.
	// Fulfills FR-003 (automatic research generation).
	Generate(ctx context.Context, topics []ResearchTopic) (*ResearchResult, error)

	// GenerateForQuery performs research for a single search query.
	GenerateForQuery(ctx context.Context, query string) (*models.Artifact, error)
}

// ResearchResult contains all artifacts generated for the research topics.
type ResearchResult struct {
	// Artifacts are the created research artifacts with IDs.
	Artifacts []*models.Artifact

	// TopicCoverage maps topics to their supporting artifact IDs.
	TopicCoverage map[string][]string

	// FailedQueries tracks queries that returned no useful results.
	FailedQueries []FailedQuery

	// Stats provides summary statistics.
	Stats ResearchStats
}

// FailedQuery records a query that did not produce useful research.
type FailedQuery struct {
	Query  string
	Topic  string
	Reason string
}

// ResearchStats summarizes the research generation results.
type ResearchStats struct {
	TotalQueries    int
	SuccessfulQueries int
	ArtifactsCreated int
	TopicsCovered   int
	TopicsUncovered int
}

// WebSearcher performs web searches and returns results.
type WebSearcher interface {
	// Search executes a web search query and returns results.
	Search(ctx context.Context, query string, maxResults int) ([]SearchResult, error)
}

// SearchResult represents a single web search result.
type SearchResult struct {
	URL         string
	Title       string
	Snippet     string
	PublishedAt string // If available
}

// ContentSynthesizer uses LLM to synthesize research from search results.
type ContentSynthesizer interface {
	// Synthesize creates a research artifact from search results.
	// Combines multiple sources into coherent, attributed content.
	Synthesize(ctx context.Context, topic string, results []SearchResult) (*SynthesisResult, error)
}

// SynthesisResult contains the synthesized research content.
type SynthesisResult struct {
	Title      string
	Content    string
	Sources    []string // Source URLs used
	Confidence models.ConfidenceLevel
}
