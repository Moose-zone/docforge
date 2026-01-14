package agents

import (
	"context"
	"fmt"
	"os"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/parser"
	"github.com/docforge/research/src/style"
)

// ValidateDocument validates a document against style rules.
func (c *client) ValidateDocument(ctx context.Context, documentPath string, opts *ValidateOptions) (*models.ValidateResult, error) {
	if opts == nil {
		opts = &ValidateOptions{}
	}

	// Check if file exists
	if _, err := os.Stat(documentPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("document not found: %s", documentPath)
	}

	// Parse the document
	p := parser.New()
	doc, err := p.ParseFile(documentPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse document: %w", err)
	}

	// Load style configuration
	config, err := c.loadStyleConfig(ctx, opts.ConfigID)
	if err != nil {
		return nil, fmt.Errorf("failed to load style config: %w", err)
	}

	// Get registry
	registry := style.DefaultRegistry()

	// Run validation
	var violations []models.StyleViolation
	if len(opts.RuleIDs) > 0 {
		violations = registry.ValidateWithRules(doc, config, opts.RuleIDs)
	} else {
		violations = registry.Validate(doc, config)
	}

	// Filter by severity if specified
	if opts.Severity != "" {
		violations = filterBySeverity(violations, opts.Severity)
	}

	// Enhance with suggestions
	suggester := style.NewSuggestionGenerator()
	violations = suggester.EnhanceViolations(violations)

	// Create result
	result := &models.ValidateResult{
		DocumentPath: documentPath,
		Violations:   violations,
	}
	result.CalculateSummary()

	return result, nil
}

// AutoFixDocument applies automatic fixes for style violations.
func (c *client) AutoFixDocument(ctx context.Context, documentPath string, opts *AutoFixOptions) (*AutoFixResult, error) {
	if opts == nil {
		opts = &AutoFixOptions{}
	}

	// Check if file exists
	if _, err := os.Stat(documentPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("document not found: %s", documentPath)
	}

	// Parse the document
	p := parser.New()
	doc, err := p.ParseFile(documentPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse document: %w", err)
	}

	// Load style configuration
	config, err := c.loadStyleConfig(ctx, opts.ConfigID)
	if err != nil {
		return nil, fmt.Errorf("failed to load style config: %w", err)
	}

	// Get registry and fixer
	registry := style.DefaultRegistry()
	fixer := style.NewAutoFixer(registry)

	// Run validation
	violations := registry.Validate(doc, config)

	// Apply fixes
	var newContent []byte
	var remaining []models.StyleViolation

	if len(opts.RuleIDs) > 0 {
		newContent, remaining, err = fixer.FixWithRules(doc, violations, opts.RuleIDs)
	} else {
		newContent, remaining, err = fixer.Fix(doc, violations)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to apply fixes: %w", err)
	}

	fixedCount := len(violations) - len(remaining)

	// Write changes unless dry run
	if !opts.DryRun && fixedCount > 0 {
		if err := os.WriteFile(documentPath, newContent, 0644); err != nil {
			return nil, fmt.Errorf("failed to write document: %w", err)
		}
	}

	return &AutoFixResult{
		DocumentPath: documentPath,
		FixedCount:   fixedCount,
		SkippedCount: len(remaining),
		Violations:   remaining,
	}, nil
}

func (c *client) loadStyleConfig(ctx context.Context, configID string) (*models.StyleConfiguration, error) {
	if configID == "" || configID == "default" {
		return c.styleStore.GetDefaultStyleConfig(ctx)
	}
	return c.styleStore.GetStyleConfig(ctx, configID)
}

func filterBySeverity(violations []models.StyleViolation, minSeverity models.Severity) []models.StyleViolation {
	severityOrder := map[models.Severity]int{
		models.SeverityInfo:    0,
		models.SeverityWarning: 1,
		models.SeverityError:   2,
	}

	minLevel := severityOrder[minSeverity]
	var filtered []models.StyleViolation

	for _, v := range violations {
		if severityOrder[v.Severity] >= minLevel {
			filtered = append(filtered, v)
		}
	}

	return filtered
}
