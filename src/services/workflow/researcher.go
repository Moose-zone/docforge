package workflow

import (
	"context"
	"fmt"
	"time"

	"github.com/docforge/research/src/llm"
	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/storage"
)

// ResearchGenerator generates research artifacts from topics.
type ResearchGenerator interface {
	// Generate creates research artifacts for all topics.
	Generate(ctx context.Context, topics []models.ResearchTopic) (*ResearchOutput, error)

	// GenerateForQuery creates a research artifact for a single query.
	GenerateForQuery(ctx context.Context, topic, query string) (*models.Artifact, error)
}

// ResearchOutput contains the results of research generation.
type ResearchOutput struct {
	// Artifacts are the generated research artifacts.
	Artifacts []*models.Artifact

	// FailedQueries tracks queries that failed to return results.
	FailedQueries []FailedQuery

	// Stats provides statistics about the research generation.
	Stats ResearchStats
}

// FailedQuery represents a query that failed to produce results.
type FailedQuery struct {
	Topic  string
	Query  string
	Reason string
}

// ResearchStats provides statistics about research generation.
type ResearchStats struct {
	TotalTopics      int
	TotalQueries     int
	SuccessfulQueries int
	ArtifactsCreated int
	ConflictsDetected int
}

// LLMResearchGenerator implements ResearchGenerator using LLM and web search.
type LLMResearchGenerator struct {
	searcher     WebSearcher
	synthesizer  ContentSynthesizer
	artifactStore storage.ArtifactStore
	provider     llm.Provider
}

// NewLLMResearchGenerator creates a new LLM-based research generator.
func NewLLMResearchGenerator(provider llm.Provider, searcher WebSearcher, artifactStore storage.ArtifactStore) *LLMResearchGenerator {
	return &LLMResearchGenerator{
		searcher:      searcher,
		synthesizer:   NewLLMContentSynthesizer(provider),
		artifactStore: artifactStore,
		provider:      provider,
	}
}

// Generate creates research artifacts for all topics.
func (g *LLMResearchGenerator) Generate(ctx context.Context, topics []models.ResearchTopic) (*ResearchOutput, error) {
	output := &ResearchOutput{
		Artifacts:     []*models.Artifact{},
		FailedQueries: []FailedQuery{},
		Stats: ResearchStats{
			TotalTopics:  len(topics),
			TotalQueries: 0,
		},
	}

	for _, topic := range topics {
		output.Stats.TotalQueries += len(topic.Queries)

		for _, query := range topic.Queries {
			select {
			case <-ctx.Done():
				return output, ctx.Err()
			default:
			}

			artifact, err := g.GenerateForQuery(ctx, topic.Topic, query)
			if err != nil {
				// Track failed query but continue (FR-012 graceful error handling)
				output.FailedQueries = append(output.FailedQueries, FailedQuery{
					Topic:  topic.Topic,
					Query:  query,
					Reason: err.Error(),
				})
				continue
			}

			if artifact != nil {
				output.Artifacts = append(output.Artifacts, artifact)
				output.Stats.ArtifactsCreated++
				output.Stats.SuccessfulQueries++
			}
		}
	}

	return output, nil
}

// GenerateForQuery creates a research artifact for a single query.
func (g *LLMResearchGenerator) GenerateForQuery(ctx context.Context, topic, query string) (*models.Artifact, error) {
	// Perform web search
	results, err := g.searcher.Search(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	if len(results.Results) == 0 {
		return nil, fmt.Errorf("no search results for query: %s", query)
	}

	// Detect conflicts in search results (FR-017)
	conflictReport, err := g.synthesizer.DetectConflicts(ctx, results)
	if err != nil {
		// Log but continue - conflicts are supplementary info
		conflictReport = &ConflictReport{HasConflicts: false}
	}

	// Synthesize content from search results
	synthesized, err := g.synthesizer.Synthesize(ctx, topic, results)
	if err != nil {
		return nil, fmt.Errorf("synthesis failed: %w", err)
	}

	// Include conflict info in synthesized content
	if conflictReport.HasConflicts {
		synthesized.HasConflicts = true
		if len(conflictReport.Conflicts) > 0 {
			synthesized.ConflictNotes = conflictReport.Conflicts[0].Description
		}
	}

	// Create artifact
	artifactID, err := models.GenerateArtifactID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate artifact ID: %w", err)
	}

	// Get primary source URL
	sourceURL := ""
	if len(results.Results) > 0 {
		sourceURL = results.Results[0].URL
	}

	now := time.Now().UTC()
	artifact := &models.Artifact{
		ID:            artifactID,
		Title:         synthesized.Title,
		Content:       synthesized.Content,
		ContentStatus: models.ContentStatusComplete,
		SourceRef: models.SourceReference{
			URL:          sourceURL,
			SourceType:   models.SourceTypeWeb,
			AccessDate:   now,
			Availability: models.AvailabilityAvailable,
		},
		RetrievalDate: now,
		Confidence:    mapConfidence(synthesized.Confidence),
		Tags:          []string{topic, "auto-generated", "prfaq-workflow"},
		Version:       1,
		CreatedAt:     now,
		ModifiedAt:    now,
	}

	// Add conflict note to content if detected
	if synthesized.HasConflicts && synthesized.ConflictNotes != "" {
		artifact.Content += fmt.Sprintf("\n\n---\n**Note**: Conflicting information detected: %s", synthesized.ConflictNotes)
	}

	// Validate artifact
	if err := artifact.Validate(); err != nil {
		return nil, fmt.Errorf("invalid artifact: %w", err)
	}

	// Save artifact if store is available
	if g.artifactStore != nil {
		if err := g.artifactStore.Save(ctx, artifact); err != nil {
			return nil, fmt.Errorf("failed to save artifact: %w", err)
		}
	}

	return artifact, nil
}

// mapConfidence maps string confidence to ConfidenceLevel.
func mapConfidence(confidence string) models.ConfidenceLevel {
	switch confidence {
	case "high":
		return models.ConfidenceHigh
	case "low":
		return models.ConfidenceLow
	default:
		return models.ConfidenceMedium
	}
}
