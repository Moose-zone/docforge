package services

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/parser"
	"github.com/docforge/research/src/storage"
	"github.com/docforge/research/src/style"
)

// StyleService provides document style validation and correction.
type StyleService struct {
	logger      *slog.Logger
	registry    *style.Registry
	configStore *storage.FileStyleConfigStore
	fixer       *style.AutoFixer
	suggester   *style.SuggestionGenerator
}

// NewStyleService creates a new style service.
func NewStyleService(baseDir string, logger *slog.Logger) *StyleService {
	if logger == nil {
		logger = slog.Default()
	}

	registry := style.DefaultRegistry()

	return &StyleService{
		logger:      logger,
		registry:    registry,
		configStore: storage.NewFileStyleConfigStore(baseDir),
		fixer:       style.NewAutoFixer(registry),
		suggester:   style.NewSuggestionGenerator(),
	}
}

// ValidateOptions configures validation behavior.
type ValidateOptions struct {
	// ConfigID is the style configuration to use.
	ConfigID string
	// RuleIDs filters to specific rules.
	RuleIDs []string
	// MinSeverity filters violations by minimum severity.
	MinSeverity models.Severity
}

// Validate validates a document against style rules.
func (s *StyleService) Validate(ctx context.Context, documentPath string, opts *ValidateOptions) (*models.ValidateResult, error) {
	start := time.Now()

	s.logger.Info("validating document",
		slog.String("path", documentPath),
		slog.String("config", opts.ConfigID),
	)

	// Parse the document
	p := parser.New()
	doc, err := p.ParseFile(documentPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse document: %w", err)
	}

	// Load style configuration
	config, err := s.loadConfig(ctx, opts.ConfigID)
	if err != nil {
		return nil, fmt.Errorf("failed to load style config: %w", err)
	}

	// Run validation
	var violations []models.StyleViolation
	if len(opts.RuleIDs) > 0 {
		violations = s.registry.ValidateWithRules(doc, config, opts.RuleIDs)
	} else {
		violations = s.registry.Validate(doc, config)
	}

	// Filter by severity
	if opts.MinSeverity != "" {
		violations = filterBySeverity(violations, opts.MinSeverity)
	}

	// Enhance with suggestions
	violations = s.suggester.EnhanceViolations(violations)

	// Create result summary
	result := &models.ValidateResult{
		DocumentPath: documentPath,
		Violations:   violations,
		Summary:      createSummary(violations),
	}

	s.logger.Info("validation complete",
		slog.String("path", documentPath),
		slog.Int("violations", len(violations)),
		slog.Duration("duration", time.Since(start)),
	)

	return result, nil
}

// AutoFixOptions configures auto-fix behavior.
type AutoFixOptions struct {
	// ConfigID is the style configuration to use.
	ConfigID string
	// RuleIDs filters to specific rules.
	RuleIDs []string
	// DryRun simulates fixes without modifying files.
	DryRun bool
}

// AutoFixResult contains the result of an auto-fix operation.
type AutoFixResult struct {
	// DocumentPath is the path to the document.
	DocumentPath string
	// FixedCount is the number of violations fixed.
	FixedCount int
	// SkippedCount is the number of violations that couldn't be fixed.
	SkippedCount int
	// Remaining contains violations that couldn't be fixed.
	Remaining []models.StyleViolation
	// Modified indicates whether the document was modified.
	Modified bool
}

// AutoFix applies automatic fixes to a document.
func (s *StyleService) AutoFix(ctx context.Context, documentPath string, opts *AutoFixOptions) (*AutoFixResult, error) {
	start := time.Now()

	s.logger.Info("auto-fixing document",
		slog.String("path", documentPath),
		slog.Bool("dry_run", opts.DryRun),
	)

	// Parse the document
	p := parser.New()
	doc, err := p.ParseFile(documentPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse document: %w", err)
	}

	// Load style configuration
	config, err := s.loadConfig(ctx, opts.ConfigID)
	if err != nil {
		return nil, fmt.Errorf("failed to load style config: %w", err)
	}

	// Run validation
	violations := s.registry.Validate(doc, config)

	// Apply fixes
	var newContent []byte
	var remaining []models.StyleViolation

	if len(opts.RuleIDs) > 0 {
		newContent, remaining, err = s.fixer.FixWithRules(doc, violations, opts.RuleIDs)
	} else {
		newContent, remaining, err = s.fixer.Fix(doc, violations)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to apply fixes: %w", err)
	}

	fixedCount := len(violations) - len(remaining)
	modified := false

	// Write changes unless dry run
	if !opts.DryRun && fixedCount > 0 {
		if err := os.WriteFile(documentPath, newContent, 0644); err != nil {
			return nil, fmt.Errorf("failed to write document: %w", err)
		}
		modified = true
	}

	result := &AutoFixResult{
		DocumentPath: documentPath,
		FixedCount:   fixedCount,
		SkippedCount: len(remaining),
		Remaining:    remaining,
		Modified:     modified,
	}

	s.logger.Info("auto-fix complete",
		slog.String("path", documentPath),
		slog.Int("fixed", fixedCount),
		slog.Int("remaining", len(remaining)),
		slog.Bool("modified", modified),
		slog.Duration("duration", time.Since(start)),
	)

	return result, nil
}

func (s *StyleService) loadConfig(ctx context.Context, configID string) (*models.StyleConfiguration, error) {
	if configID == "" || configID == "default" {
		return s.configStore.GetDefaultStyleConfig(ctx)
	}
	return s.configStore.GetStyleConfig(ctx, configID)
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

func createSummary(violations []models.StyleViolation) models.ViolationSummary {
	summary := models.ViolationSummary{
		ByRule:     make(map[string]int),
		BySeverity: make(map[models.Severity]int),
	}

	for _, v := range violations {
		summary.Total++
		summary.ByRule[v.RuleID]++
		summary.BySeverity[v.Severity]++

		if v.AutoFixable {
			summary.AutoFixable++
		}
	}

	return summary
}
