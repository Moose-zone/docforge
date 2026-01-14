package rules

import (
	"fmt"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/parser"
)

// HeadingHierarchyRule checks that headings don't skip levels.
type HeadingHierarchyRule struct{}

// ID returns the rule identifier.
func (r *HeadingHierarchyRule) ID() string {
	return "heading-hierarchy"
}

// Check validates heading hierarchy.
func (r *HeadingHierarchyRule) Check(doc *parser.Document, config *models.StyleRule) []models.StyleViolation {
	var violations []models.StyleViolation

	// Track the last heading level seen
	lastLevel := 0

	for _, section := range doc.Sections {
		level := section.Depth

		// First heading can be any level
		if lastLevel == 0 {
			lastLevel = level
			continue
		}

		// Check if we skipped a level going deeper
		if level > lastLevel+1 {
			violations = append(violations, models.StyleViolation{
				DocumentPath: doc.Path,
				Line:         section.StartLine,
				Column:       1,
				Section:      section.Ref,
				RuleID:       r.ID(),
				Severity:     config.Severity,
				Message:      fmt.Sprintf("Heading level %d skips level(s) from previous level %d", level, lastLevel),
				Suggestion:   fmt.Sprintf("Use a level %d heading or restructure the document hierarchy", lastLevel+1),
				AutoFixable:  false,
			})
		}

		lastLevel = level
	}

	return violations
}

// CanAutoFix returns whether this rule supports auto-fixing.
func (r *HeadingHierarchyRule) CanAutoFix() bool {
	return false
}

// AutoFix is not supported for this rule.
func (r *HeadingHierarchyRule) AutoFix(doc *parser.Document, violations []models.StyleViolation) ([]byte, []models.StyleViolation, error) {
	return doc.Source, violations, nil
}
