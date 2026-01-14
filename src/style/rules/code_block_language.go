package rules

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/parser"
)

// CodeBlockLanguageRule checks that code blocks specify a language.
type CodeBlockLanguageRule struct{}

// ID returns the rule identifier.
func (r *CodeBlockLanguageRule) ID() string {
	return "code-block-language"
}

// Check validates code block language specifications.
func (r *CodeBlockLanguageRule) Check(doc *parser.Document, config *models.StyleRule) []models.StyleViolation {
	var violations []models.StyleViolation

	// Get allowed languages from config
	var allowedLanguages map[string]bool
	if config.Options != nil {
		if langs, ok := config.Options["allowed_languages"].([]interface{}); ok {
			allowedLanguages = make(map[string]bool)
			for _, l := range langs {
				if s, ok := l.(string); ok {
					allowedLanguages[strings.ToLower(s)] = true
				}
			}
		}
	}

	// Get default language suggestion
	defaultLang := "text"
	if config.Options != nil {
		if v, ok := config.Options["default_language"].(string); ok {
			defaultLang = v
		}
	}

	codeBlocks := doc.GetCodeBlocks()

	for _, block := range codeBlocks {
		// Only check fenced code blocks
		if block.Type != parser.ElementTypeFencedCode {
			continue
		}

		lang := block.Attributes["language"]

		if lang == "" {
			violations = append(violations, models.StyleViolation{
				DocumentPath: doc.Path,
				Line:         block.StartLine,
				Column:       1,
				Section:      block.SectionRef,
				RuleID:       r.ID(),
				Severity:     config.Severity,
				Message:      "Code block missing language specification",
				Suggestion:   fmt.Sprintf("Add a language identifier after the opening fence (e.g., ```%s)", defaultLang),
				AutoFixable:  true,
			})
			continue
		}

		// Check if language is in allowed list
		if allowedLanguages != nil && !allowedLanguages[strings.ToLower(lang)] {
			violations = append(violations, models.StyleViolation{
				DocumentPath: doc.Path,
				Line:         block.StartLine,
				Column:       1,
				Section:      block.SectionRef,
				RuleID:       r.ID(),
				Severity:     models.SeverityWarning,
				Message:      fmt.Sprintf("Unrecognized code block language: %s", lang),
				Suggestion:   "Use a standard language identifier",
				AutoFixable:  false,
			})
		}
	}

	return violations
}

// CanAutoFix returns whether this rule supports auto-fixing.
func (r *CodeBlockLanguageRule) CanAutoFix() bool {
	return true
}

// AutoFix adds language specification to code blocks.
func (r *CodeBlockLanguageRule) AutoFix(doc *parser.Document, violations []models.StyleViolation) ([]byte, []models.StyleViolation, error) {
	if len(violations) == 0 {
		return doc.Source, violations, nil
	}

	// Filter to only this rule's violations
	var ourViolations []models.StyleViolation
	var remainingViolations []models.StyleViolation

	for _, v := range violations {
		if v.RuleID == r.ID() && v.AutoFixable {
			ourViolations = append(ourViolations, v)
		} else {
			remainingViolations = append(remainingViolations, v)
		}
	}

	if len(ourViolations) == 0 {
		return doc.Source, violations, nil
	}

	// Split source into lines
	lines := bytes.Split(doc.Source, []byte("\n"))

	// Process each violation (in reverse order to maintain line numbers)
	for i := len(ourViolations) - 1; i >= 0; i-- {
		v := ourViolations[i]
		lineIdx := v.Line - 1 // Convert to 0-indexed
		if lineIdx < 0 || lineIdx >= len(lines) {
			remainingViolations = append(remainingViolations, v)
			continue
		}

		line := lines[lineIdx]

		// Check if this is a fence line
		if bytes.HasPrefix(bytes.TrimSpace(line), []byte("```")) {
			// Add default language
			trimmed := bytes.TrimSpace(line)
			if bytes.Equal(trimmed, []byte("```")) {
				// Replace with ```text
				indent := getIndent(line)
				lines[lineIdx] = append(indent, []byte("```text")...)
			} else {
				remainingViolations = append(remainingViolations, v)
			}
		} else {
			remainingViolations = append(remainingViolations, v)
		}
	}

	return bytes.Join(lines, []byte("\n")), remainingViolations, nil
}

func getIndent(line []byte) []byte {
	for i, b := range line {
		if b != ' ' && b != '\t' {
			return line[:i]
		}
	}
	return nil
}
