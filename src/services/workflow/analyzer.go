// Package workflow provides the PR/FAQ workflow orchestration services.
package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/docforge/research/src/llm"
	"github.com/docforge/research/src/models"
)

// PromptAnalyzer analyzes writing prompts to extract research topics and audience.
type PromptAnalyzer interface {
	// Analyze extracts research topics from a writing prompt (FR-002).
	// Returns identified topics and inferred target audience.
	Analyze(ctx context.Context, prompt *models.WritingPrompt) (*AnalysisResult, error)
}

// AnalysisResult contains the results of prompt analysis.
type AnalysisResult struct {
	// Topics are the research topics identified from the prompt.
	Topics []models.ResearchTopic `json:"topics"`

	// InferredAudience is the target audience inferred from the prompt (FR-016).
	InferredAudience string `json:"inferredAudience"`

	// ProductName is the product or feature name extracted from the prompt.
	ProductName string `json:"productName"`

	// ProblemStatement is the core problem being solved.
	ProblemStatement string `json:"problemStatement"`

	// KeyFeatures are the main features mentioned in the prompt.
	KeyFeatures []string `json:"keyFeatures"`
}

// LLMPromptAnalyzer implements PromptAnalyzer using an LLM.
type LLMPromptAnalyzer struct {
	provider llm.Provider
}

// NewLLMPromptAnalyzer creates a new LLM-based prompt analyzer.
func NewLLMPromptAnalyzer(provider llm.Provider) *LLMPromptAnalyzer {
	return &LLMPromptAnalyzer{provider: provider}
}

// Analyze extracts research topics from a writing prompt.
func (a *LLMPromptAnalyzer) Analyze(ctx context.Context, prompt *models.WritingPrompt) (*AnalysisResult, error) {
	if prompt == nil {
		return nil, fmt.Errorf("prompt is nil")
	}

	systemPrompt := `You are an expert product analyst helping to create PR/FAQ documents.
Your task is to analyze a feature description and identify:
1. Key research topics that need investigation to write a compelling PR/FAQ
2. The most appropriate target audience for the document
3. The product/feature name
4. The core problem being solved
5. Key features mentioned

For each research topic, generate 2-3 specific search queries that would find relevant information.

Respond ONLY with valid JSON in this exact format:
{
  "topics": [
    {
      "topic": "Topic name",
      "queries": ["search query 1", "search query 2"],
      "priority": 1
    }
  ],
  "inferredAudience": "executives" or "internal stakeholders" or "engineering team" or "customers",
  "productName": "Name of product or feature",
  "problemStatement": "The core problem being solved",
  "keyFeatures": ["feature 1", "feature 2"]
}

Topics should be prioritized by importance (1 = highest).
Include 3-5 research topics covering: market size, competitors, technical feasibility, user needs, and relevant trends.`

	userMessage := fmt.Sprintf(`Analyze this feature description and identify research topics:

%s

Current target audience setting: %s (use this if no better audience can be inferred)`, prompt.Text, prompt.TargetAudience)

	req := &llm.CompletionRequest{
		SystemPrompt: systemPrompt,
		Messages:     []llm.Message{llm.UserMessage(userMessage)},
		MaxTokens:    2000,
		Temperature:  0.3,
	}

	resp, err := a.provider.Complete(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("LLM completion failed: %w", err)
	}

	// Parse JSON response
	result, err := parseAnalysisResult(resp.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to parse analysis result: %w", err)
	}

	// If no audience was inferred or it's empty, use the prompt's audience
	if result.InferredAudience == "" {
		result.InferredAudience = prompt.TargetAudience
	}

	return result, nil
}

// parseAnalysisResult parses the LLM response into an AnalysisResult.
func parseAnalysisResult(content string) (*AnalysisResult, error) {
	// Clean up the response - remove markdown code blocks if present
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var result AnalysisResult
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return nil, fmt.Errorf("invalid JSON response: %w", err)
	}

	// Validate we have at least some topics
	if len(result.Topics) == 0 {
		return nil, fmt.Errorf("no research topics identified")
	}

	return &result, nil
}
