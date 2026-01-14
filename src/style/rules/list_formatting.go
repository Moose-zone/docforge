package rules

import (
	"bytes"
	"fmt"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/parser"
)

// ListFormattingRule checks for consistent list markers.
type ListFormattingRule struct{}

// ID returns the rule identifier.
func (r *ListFormattingRule) ID() string {
	return "list-formatting"
}

// Check validates list formatting consistency.
func (r *ListFormattingRule) Check(doc *parser.Document, config *models.StyleRule) []models.StyleViolation {
	var violations []models.StyleViolation

	// Get preferred markers from config
	preferredUnordered := "-"
	if config.Options != nil {
		if v, ok := config.Options["unordered_marker"].(string); ok {
			preferredUnordered = v
		}
	}

	lists := doc.GetLists()

	for _, list := range lists {
		marker := list.Attributes["marker"]
		listType := list.Attributes["type"]

		// Check unordered list markers
		if listType == "unordered" {
			// Markers in goldmark are single characters like '-', '*', '+'
			if marker != preferredUnordered {
				violations = append(violations, models.StyleViolation{
					DocumentPath: doc.Path,
					Line:         list.StartLine,
					Column:       1,
					Section:      list.SectionRef,
					RuleID:       r.ID(),
					Severity:     config.Severity,
					Message:      fmt.Sprintf("Inconsistent list marker: '%s' (expected '%s')", marker, preferredUnordered),
					Suggestion:   fmt.Sprintf("Use '%s' for unordered list items", preferredUnordered),
					AutoFixable:  true,
				})
			}
		}
	}

	return violations
}

// CanAutoFix returns whether this rule supports auto-fixing.
func (r *ListFormattingRule) CanAutoFix() bool {
	return true
}

// AutoFix fixes list marker inconsistencies.
func (r *ListFormattingRule) AutoFix(doc *parser.Document, violations []models.StyleViolation) ([]byte, []models.StyleViolation, error) {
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

	// Process each violation
	for _, v := range ourViolations {
		lineIdx := v.Line - 1 // Convert to 0-indexed
		if lineIdx < 0 || lineIdx >= len(lines) {
			remainingViolations = append(remainingViolations, v)
			continue
		}

		line := lines[lineIdx]

		// Find and replace list marker
		// Look for leading whitespace followed by marker
		newLine := replaceListMarker(line, '-')
		if newLine != nil {
			lines[lineIdx] = newLine
		} else {
			remainingViolations = append(remainingViolations, v)
		}
	}

	return bytes.Join(lines, []byte("\n")), remainingViolations, nil
}

// replaceListMarker replaces *, +, or - markers with the preferred marker.
func replaceListMarker(line []byte, preferred byte) []byte {
	// Find the position of the list marker
	for i := 0; i < len(line); i++ {
		if line[i] == ' ' || line[i] == '\t' {
			continue
		}
		// Check if this is a list marker
		if line[i] == '*' || line[i] == '+' || line[i] == '-' {
			// Make sure it's followed by a space (not a thematic break)
			if i+1 < len(line) && line[i+1] == ' ' {
				newLine := make([]byte, len(line))
				copy(newLine, line)
				newLine[i] = preferred
				return newLine
			}
		}
		// Not a list item
		break
	}
	return nil
}
