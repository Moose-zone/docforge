package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/docforge/research/src/llm"
)

// ContentSynthesizer synthesizes research content from search results.
type ContentSynthesizer interface {
	// Synthesize creates a research summary from search results.
	Synthesize(ctx context.Context, topic string, results *SearchResults) (*SynthesizedContent, error)

	// DetectConflicts identifies conflicting information in search results (FR-017).
	DetectConflicts(ctx context.Context, results *SearchResults) (*ConflictReport, error)
}

// SynthesizedContent contains synthesized research content.
type SynthesizedContent struct {
	// Title is the title for the research artifact.
	Title string `json:"title"`

	// Content is the synthesized content.
	Content string `json:"content"`

	// Sources are the URLs that contributed to the synthesis.
	Sources []string `json:"sources"`

	// Confidence is the confidence level (high, medium, low).
	Confidence string `json:"confidence"`

	// HasConflicts indicates if conflicting information was detected.
	HasConflicts bool `json:"hasConflicts,omitempty"`

	// ConflictNotes describes any detected conflicts.
	ConflictNotes string `json:"conflictNotes,omitempty"`
}

// ConflictReport describes conflicts detected in research sources (FR-017).
type ConflictReport struct {
	// HasConflicts indicates if conflicts were detected.
	HasConflicts bool `json:"hasConflicts"`

	// Conflicts lists the detected conflicts.
	Conflicts []Conflict `json:"conflicts,omitempty"`
}

// Conflict describes a specific conflict between sources.
type Conflict struct {
	// Topic is what the conflict is about.
	Topic string `json:"topic"`

	// Description explains the conflict.
	Description string `json:"description"`

	// Sources are the conflicting source URLs.
	Sources []string `json:"sources"`
}

// LLMContentSynthesizer implements ContentSynthesizer using an LLM.
type LLMContentSynthesizer struct {
	provider llm.Provider
}

// NewLLMContentSynthesizer creates a new LLM-based content synthesizer.
func NewLLMContentSynthesizer(provider llm.Provider) *LLMContentSynthesizer {
	return &LLMContentSynthesizer{provider: provider}
}

// Synthesize creates a research summary from search results.
func (s *LLMContentSynthesizer) Synthesize(ctx context.Context, topic string, results *SearchResults) (*SynthesizedContent, error) {
	if results == nil || len(results.Results) == 0 {
		return nil, fmt.Errorf("no search results to synthesize")
	}

	systemPrompt := `You are a research analyst synthesizing information from web search results.
Your task is to create a comprehensive research summary from the provided search results.

Follow these guidelines:
1. Synthesize information from multiple sources into a coherent summary
2. Note any conflicting information between sources
3. Assess the confidence level based on source agreement and authority
4. Focus on factual, verifiable information
5. Include specific data points, statistics, and examples when available

Respond with JSON in this exact format:
{
  "title": "Clear, descriptive title for this research",
  "content": "Comprehensive synthesis of the research findings (2-4 paragraphs)",
  "confidence": "high" or "medium" or "low",
  "hasConflicts": true or false,
  "conflictNotes": "Description of any conflicts found (if hasConflicts is true)"
}`

	// Build context from search results
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Topic: %s\n\nSearch Results:\n\n", topic))

	var sources []string
	for i, result := range results.Results {
		sb.WriteString(fmt.Sprintf("[%d] %s\nURL: %s\nSnippet: %s\n\n", i+1, result.Title, result.URL, result.Snippet))
		sources = append(sources, result.URL)
	}

	sb.WriteString("Synthesize a research summary from these results:")

	req := &llm.CompletionRequest{
		SystemPrompt: systemPrompt,
		Messages:     []llm.Message{llm.UserMessage(sb.String())},
		MaxTokens:    2000,
		Temperature:  0.3,
	}

	resp, err := s.provider.Complete(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("LLM completion failed: %w", err)
	}

	// Parse response
	content, err := parseSynthesizedContent(resp.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to parse synthesis: %w", err)
	}

	content.Sources = sources
	return content, nil
}

// DetectConflicts identifies conflicting information in search results.
func (s *LLMContentSynthesizer) DetectConflicts(ctx context.Context, results *SearchResults) (*ConflictReport, error) {
	if results == nil || len(results.Results) < 2 {
		return &ConflictReport{HasConflicts: false}, nil
	}

	systemPrompt := `You are a research analyst checking for conflicts between sources.
Analyze the provided search results and identify any contradicting information.

Look for:
- Different statistics or numbers for the same metric
- Contradicting claims about the same topic
- Conflicting timelines or dates
- Different conclusions from different sources

Respond with JSON:
{
  "hasConflicts": true or false,
  "conflicts": [
    {
      "topic": "What the conflict is about",
      "description": "Explanation of the contradiction",
      "sources": ["url1", "url2"]
    }
  ]
}

If no conflicts, return: {"hasConflicts": false, "conflicts": []}`

	var sb strings.Builder
	sb.WriteString("Check these search results for conflicting information:\n\n")

	for i, result := range results.Results {
		sb.WriteString(fmt.Sprintf("[%d] %s\nURL: %s\nSnippet: %s\n\n", i+1, result.Title, result.URL, result.Snippet))
	}

	req := &llm.CompletionRequest{
		SystemPrompt: systemPrompt,
		Messages:     []llm.Message{llm.UserMessage(sb.String())},
		MaxTokens:    1500,
		Temperature:  0.2,
	}

	resp, err := s.provider.Complete(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("LLM completion failed: %w", err)
	}

	// Parse response
	report, err := parseConflictReport(resp.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to parse conflict report: %w", err)
	}

	return report, nil
}

// parseSynthesizedContent parses the LLM response into synthesized content.
func parseSynthesizedContent(content string) (*SynthesizedContent, error) {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var result SynthesizedContent
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	if result.Title == "" {
		return nil, fmt.Errorf("missing title in synthesis")
	}
	if result.Content == "" {
		return nil, fmt.Errorf("missing content in synthesis")
	}

	return &result, nil
}

// parseConflictReport parses the LLM response into a conflict report.
func parseConflictReport(content string) (*ConflictReport, error) {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var report ConflictReport
	if err := json.Unmarshal([]byte(content), &report); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	return &report, nil
}
