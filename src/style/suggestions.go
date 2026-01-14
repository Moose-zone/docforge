package style

import (
	"fmt"
	"strings"

	"github.com/docforge/research/src/models"
)

// SuggestionGenerator generates improvement suggestions for violations.
type SuggestionGenerator struct{}

// NewSuggestionGenerator creates a new suggestion generator.
func NewSuggestionGenerator() *SuggestionGenerator {
	return &SuggestionGenerator{}
}

// GenerateSuggestion creates a detailed suggestion for a violation.
func (g *SuggestionGenerator) GenerateSuggestion(v *models.StyleViolation) string {
	if v.Suggestion != "" {
		return v.Suggestion
	}

	// Generate rule-specific suggestions
	switch v.RuleID {
	case "heading-hierarchy":
		return g.headingHierarchySuggestion(v)
	case "broken-links":
		return g.brokenLinksSuggestion(v)
	case "list-formatting":
		return g.listFormattingSuggestion(v)
	case "code-block-language":
		return g.codeBlockLanguageSuggestion(v)
	case "max-line-length":
		return g.maxLineLengthSuggestion(v)
	case "terminology-consistency":
		return g.terminologySuggestion(v)
	case "passive-voice":
		return g.passiveVoiceSuggestion(v)
	case "sentence-length":
		return g.sentenceLengthSuggestion(v)
	default:
		return "Review and fix this issue"
	}
}

func (g *SuggestionGenerator) headingHierarchySuggestion(v *models.StyleViolation) string {
	return fmt.Sprintf("Ensure headings follow a logical hierarchy. %s", v.Message)
}

func (g *SuggestionGenerator) brokenLinksSuggestion(v *models.StyleViolation) string {
	if strings.Contains(v.Message, "file not found") {
		return "Update the link to point to an existing file, or remove the link if the content no longer exists."
	}
	if strings.Contains(v.Message, "Invalid URL") {
		return "Check the URL syntax. Ensure it starts with http://, https://, or is a valid relative path."
	}
	return "Verify the link destination exists and is accessible."
}

func (g *SuggestionGenerator) listFormattingSuggestion(v *models.StyleViolation) string {
	return "Use consistent list markers throughout the document. The recommended marker is '-' for unordered lists."
}

func (g *SuggestionGenerator) codeBlockLanguageSuggestion(v *models.StyleViolation) string {
	if strings.Contains(v.Message, "missing") {
		return "Add a language identifier after the opening ``` fence. Use 'text' for generic content, or specify the actual language (e.g., go, python, javascript)."
	}
	return "Use a recognized programming language identifier for syntax highlighting."
}

func (g *SuggestionGenerator) maxLineLengthSuggestion(v *models.StyleViolation) string {
	return "Break the line at natural boundaries:\n" +
		"  - After punctuation (periods, commas)\n" +
		"  - Before conjunctions (and, or, but)\n" +
		"  - At logical phrase boundaries\n" +
		"Avoid breaking within:\n" +
		"  - URLs (consider using reference-style links)\n" +
		"  - Code spans\n" +
		"  - Important terminology"
}

func (g *SuggestionGenerator) terminologySuggestion(v *models.StyleViolation) string {
	return "Use consistent terminology throughout the document. Pick one form of each term and use it consistently."
}

func (g *SuggestionGenerator) passiveVoiceSuggestion(v *models.StyleViolation) string {
	return "Rewrite in active voice for clearer, more direct communication.\n" +
		"Example transformations:\n" +
		"  - 'The file was created' → 'The system creates the file'\n" +
		"  - 'Errors are handled' → 'The handler processes errors'\n" +
		"  - 'Data is validated' → 'The service validates data'"
}

func (g *SuggestionGenerator) sentenceLengthSuggestion(v *models.StyleViolation) string {
	return "Break this sentence into smaller, focused statements:\n" +
		"  1. Identify the main point\n" +
		"  2. Move supporting details to separate sentences\n" +
		"  3. Use bullet points for lists of items\n" +
		"  4. Consider using headings to organize complex information"
}

// EnhanceViolations adds detailed suggestions to violations.
func (g *SuggestionGenerator) EnhanceViolations(violations []models.StyleViolation) []models.StyleViolation {
	enhanced := make([]models.StyleViolation, len(violations))
	for i, v := range violations {
		enhanced[i] = v
		if enhanced[i].Suggestion == "" {
			enhanced[i].Suggestion = g.GenerateSuggestion(&v)
		}
	}
	return enhanced
}

// GroupViolationsByRule groups violations by rule ID.
func GroupViolationsByRule(violations []models.StyleViolation) map[string][]models.StyleViolation {
	grouped := make(map[string][]models.StyleViolation)
	for _, v := range violations {
		grouped[v.RuleID] = append(grouped[v.RuleID], v)
	}
	return grouped
}

// GroupViolationsBySection groups violations by section.
func GroupViolationsBySection(violations []models.StyleViolation) map[string][]models.StyleViolation {
	grouped := make(map[string][]models.StyleViolation)
	for _, v := range violations {
		section := v.Section
		if section == "" {
			section = "(document root)"
		}
		grouped[section] = append(grouped[section], v)
	}
	return grouped
}

// GroupViolationsBySeverity groups violations by severity.
func GroupViolationsBySeverity(violations []models.StyleViolation) map[models.Severity][]models.StyleViolation {
	grouped := make(map[models.Severity][]models.StyleViolation)
	for _, v := range violations {
		grouped[v.Severity] = append(grouped[v.Severity], v)
	}
	return grouped
}
