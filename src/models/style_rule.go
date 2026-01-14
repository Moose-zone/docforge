package models

// StyleRule represents an individual rule within a style configuration.
type StyleRule struct {
	// ID is the unique rule identifier (e.g., "heading-hierarchy").
	ID string `json:"id" yaml:"id"`
	// Name is the human-readable rule name.
	Name string `json:"name" yaml:"name"`
	// Description explains what the rule checks.
	Description string `json:"description" yaml:"description"`
	// Category is the type of rule (structural, formatting, links, language).
	Category RuleCategory `json:"category" yaml:"category"`
	// Enabled indicates whether the rule is active.
	Enabled bool `json:"enabled" yaml:"enabled"`
	// Severity is the error level when the rule is violated.
	Severity Severity `json:"severity" yaml:"severity"`
	// Options contains rule-specific configuration parameters.
	Options map[string]any `json:"options,omitempty" yaml:"options,omitempty"`
	// AutoFixable indicates whether violations can be auto-corrected.
	AutoFixable bool `json:"autoFixable" yaml:"autoFixable"`
}

// DefaultRules returns the comprehensive default ruleset.
func DefaultRules() []StyleRule {
	return []StyleRule{
		{
			ID:          "heading-hierarchy",
			Name:        "Heading Hierarchy",
			Description: "Headings must not skip levels",
			Category:    RuleCategoryStructural,
			Enabled:     true,
			Severity:    SeverityError,
			AutoFixable: false,
		},
		{
			ID:          "broken-links",
			Name:        "Broken Links",
			Description: "All links must resolve",
			Category:    RuleCategoryLinks,
			Enabled:     true,
			Severity:    SeverityError,
			AutoFixable: false,
		},
		{
			ID:          "list-formatting",
			Name:        "List Formatting",
			Description: "Consistent list markers",
			Category:    RuleCategoryFormatting,
			Enabled:     true,
			Severity:    SeverityWarning,
			AutoFixable: true,
		},
		{
			ID:          "code-block-language",
			Name:        "Code Block Language",
			Description: "Code blocks must specify language",
			Category:    RuleCategoryFormatting,
			Enabled:     true,
			Severity:    SeverityWarning,
			AutoFixable: true,
		},
		{
			ID:          "max-line-length",
			Name:        "Maximum Line Length",
			Description: "Lines should not exceed limit",
			Category:    RuleCategoryFormatting,
			Enabled:     true,
			Severity:    SeverityWarning,
			Options:     map[string]any{"limit": 120},
			AutoFixable: true,
		},
		{
			ID:          "terminology-consistency",
			Name:        "Terminology Consistency",
			Description: "Consistent term usage",
			Category:    RuleCategoryLanguage,
			Enabled:     true,
			Severity:    SeverityWarning,
			AutoFixable: false,
		},
		{
			ID:          "passive-voice",
			Name:        "Passive Voice",
			Description: "Flag excessive passive voice",
			Category:    RuleCategoryLanguage,
			Enabled:     true,
			Severity:    SeverityInfo,
			AutoFixable: false,
		},
		{
			ID:          "sentence-length",
			Name:        "Sentence Length",
			Description: "Flag overly long sentences",
			Category:    RuleCategoryLanguage,
			Enabled:     true,
			Severity:    SeverityInfo,
			Options:     map[string]any{"maxWords": 40},
			AutoFixable: false,
		},
	}
}
