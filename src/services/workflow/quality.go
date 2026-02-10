package workflow

import (
	"context"
	"fmt"

	"github.com/docforge/research/src/llm"
	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/services"
	"github.com/docforge/research/src/storage"
)

// QualityScorer scores research artifacts for quality.
type QualityScorer interface {
	// ScoreArtifacts scores all provided artifacts.
	ScoreArtifacts(ctx context.Context, artifacts []*models.Artifact) (map[string]*models.QualityScore, error)

	// ScoreArtifact scores a single artifact using LLM assessment.
	ScoreArtifact(ctx context.Context, artifact *models.Artifact) (*models.QualityScore, error)
}

// LLMQualityScorer implements QualityScorer using LLM and existing quality service.
type LLMQualityScorer struct {
	provider      llm.Provider
	qualityStore  storage.QualityScoreStore
	artifactStore storage.ArtifactStore
	qualitySvc    *services.QualityScoreService
}

// NewLLMQualityScorer creates a new LLM-based quality scorer.
func NewLLMQualityScorer(
	provider llm.Provider,
	qualityStore storage.QualityScoreStore,
	artifactStore storage.ArtifactStore,
) *LLMQualityScorer {
	var qualitySvc *services.QualityScoreService
	if qualityStore != nil && artifactStore != nil {
		qualitySvc = services.NewQualityScoreService(qualityStore, artifactStore, nil)
	}

	return &LLMQualityScorer{
		provider:      provider,
		qualityStore:  qualityStore,
		artifactStore: artifactStore,
		qualitySvc:    qualitySvc,
	}
}

// ScoreArtifacts scores all provided artifacts.
func (s *LLMQualityScorer) ScoreArtifacts(ctx context.Context, artifacts []*models.Artifact) (map[string]*models.QualityScore, error) {
	scores := make(map[string]*models.QualityScore)

	for _, artifact := range artifacts {
		select {
		case <-ctx.Done():
			return scores, ctx.Err()
		default:
		}

		score, err := s.ScoreArtifact(ctx, artifact)
		if err != nil {
			// Log but continue - scoring failures shouldn't block the workflow
			continue
		}

		scores[artifact.ID] = score
	}

	return scores, nil
}

// ScoreArtifact scores a single artifact using LLM assessment.
func (s *LLMQualityScorer) ScoreArtifact(ctx context.Context, artifact *models.Artifact) (*models.QualityScore, error) {
	if artifact == nil {
		return nil, fmt.Errorf("artifact is nil")
	}

	// Use LLM to assess quality
	systemPrompt := `You are a research quality assessor. Evaluate research artifacts for quality.

Score on a scale from 0.0 to 1.0 based on:
- Source credibility (authoritative sources score higher)
- Specificity (concrete data/statistics score higher)
- Recency (recent information scores higher)
- Relevance (focused content scores higher)
- Objectivity (balanced, factual content scores higher)

Respond with ONLY a JSON object:
{"score": 0.XX, "reason": "Brief explanation of the score"}`

	userPrompt := fmt.Sprintf(`Assess this research artifact:

Title: %s

Content:
%s

Source: %s

Provide a quality score between 0.0 and 1.0.`, artifact.Title, truncate(artifact.Content, 2000), artifact.SourceRef.URL)

	req := &llm.CompletionRequest{
		SystemPrompt: systemPrompt,
		Messages:     []llm.Message{llm.UserMessage(userPrompt)},
		MaxTokens:    500,
		Temperature:  0.2,
	}

	resp, err := s.provider.Complete(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("LLM completion failed: %w", err)
	}

	// Parse response
	scoreResult, err := parseQualityAssessment(resp.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to parse quality assessment: %w", err)
	}

	// Save score using existing quality service if available
	if s.qualitySvc != nil {
		_, err := s.qualitySvc.SetQualityScore(ctx, services.SetQualityScoreOptions{
			ArtifactID: artifact.ID,
			Score:      scoreResult.Score,
			Reason:     scoreResult.Reason,
			Assessor:   "prfaq-workflow-auto",
		})
		if err != nil {
			// Log but don't fail - we still have the score
		}
	}

	return &models.QualityScore{
		Value:    models.RoundQualityScore(scoreResult.Score),
		Assessor: "prfaq-workflow-auto",
	}, nil
}

// qualityAssessmentResult holds the parsed LLM response.
type qualityAssessmentResult struct {
	Score  float64 `json:"score"`
	Reason string  `json:"reason"`
}

// parseQualityAssessment parses the LLM response.
func parseQualityAssessment(content string) (*qualityAssessmentResult, error) {
	content = cleanJSON(content)

	var result qualityAssessmentResult
	if err := parseJSON(content, &result); err != nil {
		return nil, err
	}

	if result.Score < 0 || result.Score > 1 {
		return nil, fmt.Errorf("invalid score: %f (must be 0.0-1.0)", result.Score)
	}

	return &result, nil
}
