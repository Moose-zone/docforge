package rules

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/parser"
)

// TerminologyConsistencyRule checks for consistent term usage.
type TerminologyConsistencyRule struct{}

// ID returns the rule identifier.
func (r *TerminologyConsistencyRule) ID() string {
	return "terminology-consistency"
}

// Check validates terminology consistency.
func (r *TerminologyConsistencyRule) Check(doc *parser.Document, config *models.StyleRule) []models.StyleViolation {
	var violations []models.StyleViolation

	// Get term mappings from config
	// Format: {"API": ["api", "Api"], "ID": ["id", "Id"]}
	termMappings := make(map[string][]string)
	if config.Options != nil {
		if terms, ok := config.Options["terms"].(map[string]interface{}); ok {
			for preferred, variants := range terms {
				if variantList, ok := variants.([]interface{}); ok {
					for _, v := range variantList {
						if s, ok := v.(string); ok {
							termMappings[preferred] = append(termMappings[preferred], s)
						}
					}
				}
			}
		}
	}

	// Default term mappings if none configured
	if len(termMappings) == 0 {
		termMappings = map[string][]string{
			"API":        {"api", "Api"},
			"ID":         {"id", "Id"},
			"URL":        {"url", "Url"},
			"HTTP":       {"http", "Http"},
			"JavaScript": {"javascript", "Javascript", "JAVASCRIPT"},
			"TypeScript": {"typescript", "Typescript", "TYPESCRIPT"},
		}
	}

	lines := bytes.Split(doc.Source, []byte("\n"))
	inCodeBlock := false

	for lineNum, line := range lines {
		lineNo := lineNum + 1

		// Track code blocks - don't check code
		if bytes.HasPrefix(bytes.TrimSpace(line), []byte("```")) {
			inCodeBlock = !inCodeBlock
			continue
		}
		if inCodeBlock {
			continue
		}

		// Skip inline code
		lineStr := string(line)

		// Check each term mapping
		for preferred, variants := range termMappings {
			for _, variant := range variants {
				// Create a word-boundary aware pattern
				pattern := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(variant) + `\b`)
				matches := pattern.FindAllStringIndex(lineStr, -1)

				for _, match := range matches {
					// Check if it's in inline code
					if isInInlineCode(lineStr, match[0]) {
						continue
					}

					// Get the actual text found
					found := lineStr[match[0]:match[1]]
					if found != preferred {
						section := findSectionForLine(doc, lineNo)
						violations = append(violations, models.StyleViolation{
							DocumentPath: doc.Path,
							Line:         lineNo,
							Column:       match[0] + 1,
							Section:      section,
							RuleID:       r.ID(),
							Severity:     config.Severity,
							Message:      fmt.Sprintf("Inconsistent terminology: '%s' should be '%s'", found, preferred),
							Suggestion:   fmt.Sprintf("Replace '%s' with '%s'", found, preferred),
							AutoFixable:  false,
						})
					}
				}
			}
		}
	}

	return violations
}

// isInInlineCode checks if a position is within inline code (backticks).
func isInInlineCode(line string, pos int) bool {
	inCode := false
	for i := 0; i < pos && i < len(line); i++ {
		if line[i] == '`' {
			inCode = !inCode
		}
	}
	return inCode
}

// CanAutoFix returns whether this rule supports auto-fixing.
func (r *TerminologyConsistencyRule) CanAutoFix() bool {
	return false // Terminology changes may have unintended consequences
}

// AutoFix is not supported for this rule.
func (r *TerminologyConsistencyRule) AutoFix(doc *parser.Document, violations []models.StyleViolation) ([]byte, []models.StyleViolation, error) {
	return doc.Source, violations, nil
}

// DetectInconsistentTerms finds terms that are used inconsistently.
// Returns a map of term -> [variants found] for terms that appear in multiple forms.
func DetectInconsistentTerms(doc *parser.Document) map[string][]string {
	termCounts := make(map[string]int)
	lines := bytes.Split(doc.Source, []byte("\n"))
	inCodeBlock := false

	for _, line := range lines {
		if bytes.HasPrefix(bytes.TrimSpace(line), []byte("```")) {
			inCodeBlock = !inCodeBlock
			continue
		}
		if inCodeBlock {
			continue
		}

		// Extract words
		words := extractWords(string(line))
		for _, word := range words {
			termCounts[word]++
		}
	}

	// Group by lowercase to find inconsistencies
	lowerToVariants := make(map[string]map[string]int)
	for term, count := range termCounts {
		lower := strings.ToLower(term)
		if _, ok := lowerToVariants[lower]; !ok {
			lowerToVariants[lower] = make(map[string]int)
		}
		lowerToVariants[lower][term] = count
	}

	// Return only inconsistent terms (multiple variants)
	result := make(map[string][]string)
	for _, variants := range lowerToVariants {
		if len(variants) > 1 {
			var variantList []string
			for v := range variants {
				variantList = append(variantList, v)
			}
			// Use the most common as the key
			var mostCommon string
			maxCount := 0
			for v, c := range variants {
				if c > maxCount {
					mostCommon = v
					maxCount = c
				}
			}
			result[mostCommon] = variantList
		}
	}

	return result
}

// extractWords extracts words from text, excluding inline code.
func extractWords(text string) []string {
	var words []string
	inCode := false
	var current strings.Builder

	for _, r := range text {
		if r == '`' {
			inCode = !inCode
			continue
		}
		if inCode {
			continue
		}
		if isWordChar(r) {
			current.WriteRune(r)
		} else if current.Len() > 0 {
			words = append(words, current.String())
			current.Reset()
		}
	}
	if current.Len() > 0 {
		words = append(words, current.String())
	}

	return words
}

func isWordChar(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_'
}
