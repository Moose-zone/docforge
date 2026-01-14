// Package rules provides style validation rules for document checking.
package rules

import (
	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/parser"
)

// Rule defines the interface for style rules.
type Rule interface {
	// ID returns the rule identifier.
	ID() string

	// Check validates the document and returns violations.
	Check(doc *parser.Document, config *models.StyleRule) []models.StyleViolation

	// CanAutoFix returns whether this rule supports auto-fixing.
	CanAutoFix() bool

	// AutoFix attempts to fix violations and returns the corrected content.
	// Returns the modified content and remaining violations that couldn't be fixed.
	AutoFix(doc *parser.Document, violations []models.StyleViolation) ([]byte, []models.StyleViolation, error)
}
