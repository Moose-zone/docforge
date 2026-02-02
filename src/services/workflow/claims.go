package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/docforge/research/src/llm"
	"github.com/docforge/research/src/models"
)

// ClaimExtractor extracts and verifies factual claims from document sections.
type ClaimExtractor interface {
	// ExtractClaims identifies factual claims from a section (FR-007).
	ExtractClaims(ctx context.Context, section *models.SectionContent) ([]models.Claim, error)

	// MarkUnverifiedClaims marks claims that lack supporting research (FR-015).
	MarkUnverifiedClaims(claims []models.Claim, artifacts []*models.Artifact) []models.Claim
}

// LLMClaimExtractor implements ClaimExtractor using an LLM.
type LLMClaimExtractor struct {
	provider llm.Provider
}

// NewLLMClaimExtractor creates a new LLM-based claim extractor.
func NewLLMClaimExtractor(provider llm.Provider) *LLMClaimExtractor {
	return &LLMClaimExtractor{provider: provider}
}

// ExtractClaims identifies factual claims from a section.
func (e *LLMClaimExtractor) ExtractClaims(ctx context.Context, section *models.SectionContent) ([]models.Claim, error) {
	if section == nil {
		return nil, fmt.Errorf("section is nil")
	}

	systemPrompt := `You are an expert at identifying factual claims in documents.
Extract claims that:
- Make specific factual assertions (statistics, market data, performance metrics)
- Could be verified against research sources
- Are not opinions or value judgments

Do NOT extract:
- General descriptions of features
- Opinions or subjective statements
- Future predictions without data backing

Respond with JSON array:
[
  {"text": "The specific claim text as it appears in the document"}
]

If no verifiable claims are found, respond with an empty array: []`

	userPrompt := fmt.Sprintf("Extract factual claims from this %s section:\n\n%s", section.Section, section.Content)

	req := &llm.CompletionRequest{
		SystemPrompt: systemPrompt,
		Messages:     []llm.Message{llm.UserMessage(userPrompt)},
		MaxTokens:    1500,
		Temperature:  0.2,
	}

	resp, err := e.provider.Complete(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("LLM completion failed: %w", err)
	}

	claims, err := parseClaims(resp.Content, section.Section)
	if err != nil {
		return nil, fmt.Errorf("failed to parse claims: %w", err)
	}

	return claims, nil
}

// MarkUnverifiedClaims marks claims based on available research.
func (e *LLMClaimExtractor) MarkUnverifiedClaims(claims []models.Claim, artifacts []*models.Artifact) []models.Claim {
	// Build a simple text corpus from artifacts for matching
	var corpus strings.Builder
	for _, art := range artifacts {
		corpus.WriteString(strings.ToLower(art.Title))
		corpus.WriteString(" ")
		corpus.WriteString(strings.ToLower(art.Content))
		corpus.WriteString(" ")
	}
	corpusText := corpus.String()

	// Check each claim for potential support
	for i := range claims {
		// Extract key terms from the claim
		claimTerms := extractKeyTerms(claims[i].Text)

		// Count how many key terms appear in the corpus
		matchCount := 0
		for _, term := range claimTerms {
			if strings.Contains(corpusText, strings.ToLower(term)) {
				matchCount++
			}
		}

		// If less than half the terms match, mark as unverified
		// This is a simple heuristic - US4 will do semantic matching
		if len(claimTerms) > 0 && float64(matchCount)/float64(len(claimTerms)) < 0.5 {
			claims[i].Verification = models.ClaimUnverified
		}
	}

	return claims
}

// parseClaims parses the LLM response into claims.
func parseClaims(content string, section models.PRFAQSection) ([]models.Claim, error) {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var rawClaims []struct {
		Text string `json:"text"`
	}

	if err := json.Unmarshal([]byte(content), &rawClaims); err != nil {
		return nil, fmt.Errorf("invalid claims JSON: %w", err)
	}

	var claims []models.Claim
	for _, raw := range rawClaims {
		if raw.Text == "" {
			continue
		}

		claim, err := models.NewClaim(raw.Text, section)
		if err != nil {
			continue // Skip invalid claims
		}
		claims = append(claims, *claim)
	}

	return claims, nil
}

// extractKeyTerms extracts important terms from text for matching.
func extractKeyTerms(text string) []string {
	// Simple extraction: split on spaces, filter short words
	words := strings.Fields(text)
	var terms []string

	// Common stop words to ignore
	stopWords := map[string]bool{
		"the": true, "a": true, "an": true, "and": true, "or": true,
		"is": true, "are": true, "was": true, "were": true, "be": true,
		"have": true, "has": true, "had": true, "do": true, "does": true,
		"did": true, "will": true, "would": true, "could": true, "should": true,
		"may": true, "might": true, "must": true, "can": true,
		"of": true, "in": true, "on": true, "at": true, "to": true,
		"for": true, "with": true, "by": true, "from": true, "as": true,
		"this": true, "that": true, "these": true, "those": true,
		"it": true, "its": true, "they": true, "their": true, "them": true,
	}

	for _, word := range words {
		// Clean the word
		word = strings.ToLower(strings.Trim(word, ".,!?\"'()[]{}:;"))

		// Skip short words and stop words
		if len(word) <= 2 || stopWords[word] {
			continue
		}

		// Check if it's a number (likely a statistic)
		if isNumeric(word) {
			terms = append(terms, word)
			continue
		}

		// Include longer words
		if len(word) >= 4 {
			terms = append(terms, word)
		}
	}

	return terms
}

// isNumeric checks if a string represents a number (including percentages).
func isNumeric(s string) bool {
	s = strings.TrimSuffix(s, "%")
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, ".", "")

	if len(s) == 0 {
		return false
	}

	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
