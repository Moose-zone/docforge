package style

import (
	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/parser"
	"github.com/docforge/research/src/style/rules"
)

// AutoFixer applies automatic fixes to documents.
type AutoFixer struct {
	registry *Registry
}

// NewAutoFixer creates a new auto fixer.
func NewAutoFixer(registry *Registry) *AutoFixer {
	return &AutoFixer{registry: registry}
}

// Fix applies auto-fixes for all fixable violations.
// Returns the modified content and any remaining violations that couldn't be fixed.
func (f *AutoFixer) Fix(doc *parser.Document, violations []models.StyleViolation) ([]byte, []models.StyleViolation, error) {
	content := doc.Source
	remaining := make([]models.StyleViolation, 0)

	// Group violations by rule for batch processing
	byRule := make(map[string][]models.StyleViolation)
	for _, v := range violations {
		if v.AutoFixable {
			byRule[v.RuleID] = append(byRule[v.RuleID], v)
		} else {
			remaining = append(remaining, v)
		}
	}

	// Apply fixes for each rule
	for ruleID, ruleViolations := range byRule {
		rule, ok := f.registry.Get(ruleID)
		if !ok {
			remaining = append(remaining, ruleViolations...)
			continue
		}

		if !rule.CanAutoFix() {
			remaining = append(remaining, ruleViolations...)
			continue
		}

		// Create a temporary document with current content
		tempDoc := &parser.Document{
			Source: content,
			Path:   doc.Path,
		}

		newContent, unfixed, err := rule.AutoFix(tempDoc, ruleViolations)
		if err != nil {
			remaining = append(remaining, ruleViolations...)
			continue
		}

		content = newContent
		remaining = append(remaining, unfixed...)
	}

	return content, remaining, nil
}

// FixWithRules applies auto-fixes for specific rules only.
func (f *AutoFixer) FixWithRules(doc *parser.Document, violations []models.StyleViolation, ruleIDs []string) ([]byte, []models.StyleViolation, error) {
	// Build set of allowed rules
	allowedRules := make(map[string]bool)
	for _, id := range ruleIDs {
		allowedRules[id] = true
	}

	// Filter violations to only allowed rules
	var toFix []models.StyleViolation
	var remaining []models.StyleViolation

	for _, v := range violations {
		if allowedRules[v.RuleID] && v.AutoFixable {
			toFix = append(toFix, v)
		} else {
			remaining = append(remaining, v)
		}
	}

	if len(toFix) == 0 {
		return doc.Source, violations, nil
	}

	content, unfixed, err := f.Fix(&parser.Document{
		Source: doc.Source,
		Path:   doc.Path,
	}, toFix)

	remaining = append(remaining, unfixed...)
	return content, remaining, err
}

// DryRun simulates fixes without modifying the document.
// Returns what would be fixed and what would remain.
func (f *AutoFixer) DryRun(doc *parser.Document, violations []models.StyleViolation) (fixable int, unfixable int) {
	for _, v := range violations {
		if v.AutoFixable {
			rule, ok := f.registry.Get(v.RuleID)
			if ok && rule.CanAutoFix() {
				fixable++
				continue
			}
		}
		unfixable++
	}
	return
}

// AutoFixableRules returns the list of rules that support auto-fixing.
func (f *AutoFixer) AutoFixableRules() []string {
	var fixable []string
	for _, id := range f.registry.List() {
		rule, ok := f.registry.Get(id)
		if ok && rule.CanAutoFix() {
			fixable = append(fixable, id)
		}
	}
	return fixable
}

// ApplyFix is a convenience function that validates, fixes, and returns results.
func ApplyFix(doc *parser.Document, config *models.StyleConfiguration) (*FixResult, error) {
	registry := DefaultRegistry()
	fixer := NewAutoFixer(registry)

	// First validate
	violations := registry.Validate(doc, config)

	// Then fix
	newContent, remaining, err := fixer.Fix(doc, violations)
	if err != nil {
		return nil, err
	}

	return &FixResult{
		OriginalViolations: len(violations),
		FixedCount:         len(violations) - len(remaining),
		RemainingCount:     len(remaining),
		Remaining:          remaining,
		ModifiedContent:    newContent,
	}, nil
}

// FixResult contains the result of an auto-fix operation.
type FixResult struct {
	// OriginalViolations is the count before fixing.
	OriginalViolations int
	// FixedCount is the number of violations fixed.
	FixedCount int
	// RemainingCount is the number of violations remaining.
	RemainingCount int
	// Remaining contains violations that couldn't be fixed.
	Remaining []models.StyleViolation
	// ModifiedContent is the document content after fixes.
	ModifiedContent []byte
}

// Ensure rules implement the Rule interface.
var (
	_ rules.Rule = (*rules.HeadingHierarchyRule)(nil)
	_ rules.Rule = (*rules.BrokenLinksRule)(nil)
	_ rules.Rule = (*rules.ListFormattingRule)(nil)
	_ rules.Rule = (*rules.CodeBlockLanguageRule)(nil)
	_ rules.Rule = (*rules.MaxLineLengthRule)(nil)
	_ rules.Rule = (*rules.TerminologyConsistencyRule)(nil)
	_ rules.Rule = (*rules.PassiveVoiceRule)(nil)
	_ rules.Rule = (*rules.SentenceLengthRule)(nil)
)
