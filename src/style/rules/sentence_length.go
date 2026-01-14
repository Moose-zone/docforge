package rules

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/parser"
)

// SentenceLengthRule flags overly long sentences.
type SentenceLengthRule struct{}

// ID returns the rule identifier.
func (r *SentenceLengthRule) ID() string {
	return "sentence-length"
}

// Check validates sentence lengths.
func (r *SentenceLengthRule) Check(doc *parser.Document, config *models.StyleRule) []models.StyleViolation {
	var violations []models.StyleViolation

	// Get max words from config (default 40)
	maxWords := 40
	if config.Options != nil {
		if v, ok := config.Options["max_words"].(int); ok {
			maxWords = v
		} else if v, ok := config.Options["max_words"].(float64); ok {
			maxWords = int(v)
		}
	}

	lines := bytes.Split(doc.Source, []byte("\n"))
	inCodeBlock := false

	// Build continuous text for sentence detection
	var textBuilder strings.Builder
	lineStarts := make(map[int]int) // text offset -> line number

	for lineNum, line := range lines {
		lineNo := lineNum + 1

		// Track code blocks
		if bytes.HasPrefix(bytes.TrimSpace(line), []byte("```")) {
			inCodeBlock = !inCodeBlock
			continue
		}
		if inCodeBlock {
			continue
		}

		// Skip headings
		trimmed := bytes.TrimSpace(line)
		if bytes.HasPrefix(trimmed, []byte("#")) {
			continue
		}

		// Skip lists for now (they're often not full sentences)
		if bytes.HasPrefix(trimmed, []byte("-")) || bytes.HasPrefix(trimmed, []byte("*")) || bytes.HasPrefix(trimmed, []byte("+")) {
			continue
		}

		// Skip numbered lists
		if len(trimmed) > 0 && unicode.IsDigit(rune(trimmed[0])) {
			continue
		}

		offset := textBuilder.Len()
		lineStarts[offset] = lineNo
		textBuilder.Write(line)
		textBuilder.WriteString(" ")
	}

	text := textBuilder.String()

	// Split into sentences and check each
	sentences := splitSentences(text)
	textOffset := 0

	for _, sentence := range sentences {
		// Find where this sentence starts in the text
		idx := strings.Index(text[textOffset:], sentence)
		if idx >= 0 {
			sentenceStart := textOffset + idx
			textOffset = sentenceStart + len(sentence)

			// Count words
			words := countWords(sentence)
			if words > maxWords {
				// Find the line number
				lineNo := findLineForOffset(lineStarts, sentenceStart)
				section := findSectionForLine(doc, lineNo)

				// Truncate sentence for display
				display := sentence
				if len(display) > 60 {
					display = display[:57] + "..."
				}

				violations = append(violations, models.StyleViolation{
					DocumentPath: doc.Path,
					Line:         lineNo,
					Column:       1,
					Section:      section,
					RuleID:       r.ID(),
					Severity:     config.Severity,
					Message:      fmt.Sprintf("Sentence has %d words (max %d): '%s'", words, maxWords, display),
					Suggestion:   "Break this sentence into shorter, clearer sentences",
					AutoFixable:  false,
				})
			}
		}
	}

	return violations
}

// splitSentences splits text into sentences.
func splitSentences(text string) []string {
	var sentences []string
	var current strings.Builder

	inQuote := false
	inParens := 0

	for i, r := range text {
		current.WriteRune(r)

		// Track quotes and parentheses
		if r == '"' || r == '\'' {
			inQuote = !inQuote
		}
		if r == '(' {
			inParens++
		}
		if r == ')' && inParens > 0 {
			inParens--
		}

		// Check for sentence end
		if (r == '.' || r == '!' || r == '?') && !inQuote && inParens == 0 {
			// Make sure it's not an abbreviation (simple check)
			if !isAbbreviation(text, i) {
				sentence := strings.TrimSpace(current.String())
				if len(sentence) > 0 {
					sentences = append(sentences, sentence)
				}
				current.Reset()
			}
		}
	}

	// Add any remaining text
	remaining := strings.TrimSpace(current.String())
	if len(remaining) > 0 {
		sentences = append(sentences, remaining)
	}

	return sentences
}

// isAbbreviation checks if the period at position i is part of an abbreviation.
func isAbbreviation(text string, i int) bool {
	if i == 0 {
		return false
	}

	// Common abbreviations
	abbrevs := []string{"Mr.", "Mrs.", "Ms.", "Dr.", "Prof.", "Sr.", "Jr.", "vs.", "etc.", "i.e.", "e.g."}

	// Check if any abbreviation ends at this position
	for _, abbrev := range abbrevs {
		start := i - len(abbrev) + 1
		if start >= 0 && strings.EqualFold(text[start:i+1], abbrev) {
			return true
		}
	}

	// Check for single letter abbreviations (e.g., "A.", "B.")
	if i >= 1 && unicode.IsLetter(rune(text[i-1])) {
		if i >= 2 && !unicode.IsLetter(rune(text[i-2])) {
			return true
		}
	}

	return false
}

// countWords counts words in a sentence.
func countWords(sentence string) int {
	words := 0
	inWord := false

	for _, r := range sentence {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if !inWord {
				words++
				inWord = true
			}
		} else {
			inWord = false
		}
	}

	return words
}

// findLineForOffset finds the line number for a text offset.
func findLineForOffset(lineStarts map[int]int, offset int) int {
	lineNo := 1
	for startOffset, line := range lineStarts {
		if startOffset <= offset && line > 0 {
			if line > lineNo || startOffset > 0 {
				lineNo = line
			}
		}
	}
	return lineNo
}

// CanAutoFix returns whether this rule supports auto-fixing.
func (r *SentenceLengthRule) CanAutoFix() bool {
	return false
}

// AutoFix is not supported for this rule.
func (r *SentenceLengthRule) AutoFix(doc *parser.Document, violations []models.StyleViolation) ([]byte, []models.StyleViolation, error) {
	return doc.Source, violations, nil
}
