package models

// StyleViolation represents a detected deviation from style rules.
type StyleViolation struct {
	// ID is the unique violation identifier (format: viol-<uuid8>).
	ID string `json:"id"`
	// DocumentPath is the path to the document containing the violation.
	DocumentPath string `json:"documentPath"`
	// Line is the line number where the violation occurs (1-indexed).
	Line int `json:"line"`
	// Column is the column number where the violation starts (1-indexed, optional).
	Column int `json:"column,omitempty"`
	// Section is the section heading where the violation occurs (optional).
	Section string `json:"section,omitempty"`
	// RuleID is the ID of the violated rule.
	RuleID string `json:"ruleId"`
	// Severity is the severity level from the rule.
	Severity Severity `json:"severity"`
	// Message is the human-readable description of the violation.
	Message string `json:"message"`
	// Suggestion is the suggested correction text (optional).
	Suggestion string `json:"suggestion,omitempty"`
	// AutoFixable indicates whether this specific violation can be auto-fixed.
	AutoFixable bool `json:"autoFixable"`
}

// ViolationSummary provides a count summary of violations.
type ViolationSummary struct {
	// Total is the total number of violations.
	Total int `json:"total"`
	// Errors is the count of error-level violations.
	Errors int `json:"errors"`
	// Warnings is the count of warning-level violations.
	Warnings int `json:"warnings"`
	// Info is the count of info-level violations.
	Info int `json:"info"`
	// AutoFixable is the count of auto-fixable violations.
	AutoFixable int `json:"autoFixable"`
	// ByRule maps rule ID to count.
	ByRule map[string]int `json:"byRule,omitempty"`
	// BySeverity maps severity to count.
	BySeverity map[Severity]int `json:"bySeverity,omitempty"`
}

// ValidateResult contains the results of a style validation.
type ValidateResult struct {
	// DocumentPath is the path that was validated.
	DocumentPath string `json:"documentPath"`
	// Violations is the list of detected violations.
	Violations []StyleViolation `json:"violations"`
	// FixedCount is the number of auto-fixed violations (if AutoFix was enabled).
	FixedCount int `json:"fixedCount,omitempty"`
	// Summary provides counts by severity.
	Summary ViolationSummary `json:"summary"`
}

// CalculateSummary computes the summary from violations.
func (r *ValidateResult) CalculateSummary() {
	r.Summary = ViolationSummary{
		ByRule:     make(map[string]int),
		BySeverity: make(map[Severity]int),
	}
	for _, v := range r.Violations {
		r.Summary.Total++
		r.Summary.ByRule[v.RuleID]++
		r.Summary.BySeverity[v.Severity]++

		switch v.Severity {
		case SeverityError:
			r.Summary.Errors++
		case SeverityWarning:
			r.Summary.Warnings++
		case SeverityInfo:
			r.Summary.Info++
		}

		if v.AutoFixable {
			r.Summary.AutoFixable++
		}
	}
}

// HasErrors returns true if there are any error-level violations.
func (r *ValidateResult) HasErrors() bool {
	return r.Summary.Errors > 0
}

// HasViolations returns true if there are any violations.
func (r *ValidateResult) HasViolations() bool {
	return len(r.Violations) > 0
}
