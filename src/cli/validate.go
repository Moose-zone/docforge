package cli

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/services"
	"github.com/spf13/cobra"
)

var (
	validateConfigID    string
	validateRules       []string
	validateMinSeverity string
	validateFix         bool
	validateDryRun      bool
)

var validateCmd = &cobra.Command{
	Use:   "validate <document>",
	Short: "Validate a document against style rules",
	Long: `Validate a markdown document against configured style rules.

The validate command checks documents for:
  - Heading hierarchy (no skipped levels)
  - Broken links (internal file references)
  - List formatting consistency
  - Code block language specifications
  - Line length limits
  - Terminology consistency
  - Passive voice usage
  - Sentence length

Examples:
  # Validate a document
  docforge-research validate docs/design.md

  # Validate with specific rules only
  docforge-research validate docs/design.md --rules heading-hierarchy,broken-links

  # Validate and auto-fix issues
  docforge-research validate docs/design.md --fix

  # Dry run to see what would be fixed
  docforge-research validate docs/design.md --fix --dry-run

  # Use a custom style configuration
  docforge-research validate docs/design.md --config style-abc12345

  # Filter by minimum severity
  docforge-research validate docs/design.md --severity warning`,
	Args: cobra.ExactArgs(1),
	RunE: runValidate,
}

func init() {
	rootCmd.AddCommand(validateCmd)

	validateCmd.Flags().StringVarP(&validateConfigID, "config", "c", "", "Style configuration ID (default: use default config)")
	validateCmd.Flags().StringSliceVarP(&validateRules, "rules", "r", nil, "Comma-separated list of rule IDs to run")
	validateCmd.Flags().StringVarP(&validateMinSeverity, "severity", "s", "", "Minimum severity to report (info, warning, error)")
	validateCmd.Flags().BoolVarP(&validateFix, "fix", "f", false, "Automatically fix fixable violations")
	validateCmd.Flags().BoolVar(&validateDryRun, "dry-run", false, "Show what would be fixed without modifying files (use with --fix)")
}

func runValidate(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	documentPath := args[0]

	// Check if file exists
	if _, err := os.Stat(documentPath); os.IsNotExist(err) {
		return fmt.Errorf("document not found: %s", documentPath)
	}

	// Create logger
	var logger *slog.Logger
	if IsVerbose() {
		logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug}))
	} else {
		logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	}

	// Create style service
	svc := services.NewStyleService(GetBaseDir(), logger)

	if validateFix {
		return runAutoFix(ctx, svc, documentPath)
	}

	return runValidation(ctx, svc, documentPath)
}

func runValidation(ctx context.Context, svc *services.StyleService, documentPath string) error {
	opts := &services.ValidateOptions{
		ConfigID: validateConfigID,
		RuleIDs:  validateRules,
	}

	if validateMinSeverity != "" {
		opts.MinSeverity = models.Severity(validateMinSeverity)
	}

	result, err := svc.Validate(ctx, documentPath, opts)
	if err != nil {
		return err
	}

	if GetOutputFormat() == "json" {
		return NewOutputFormatter("json").Print(result)
	}

	return outputValidationText(result)
}

func runAutoFix(ctx context.Context, svc *services.StyleService, documentPath string) error {
	opts := &services.AutoFixOptions{
		ConfigID: validateConfigID,
		RuleIDs:  validateRules,
		DryRun:   validateDryRun,
	}

	result, err := svc.AutoFix(ctx, documentPath, opts)
	if err != nil {
		return err
	}

	if GetOutputFormat() == "json" {
		return NewOutputFormatter("json").Print(result)
	}

	return outputAutoFixText(result)
}

func outputValidationText(result *models.ValidateResult) error {
	if len(result.Violations) == 0 {
		fmt.Printf("✓ %s: No style violations found\n", result.DocumentPath)
		return nil
	}

	fmt.Printf("Style violations in %s:\n\n", result.DocumentPath)

	// Group by severity
	bySeverity := map[models.Severity][]models.StyleViolation{
		models.SeverityError:   {},
		models.SeverityWarning: {},
		models.SeverityInfo:    {},
	}

	for _, v := range result.Violations {
		bySeverity[v.Severity] = append(bySeverity[v.Severity], v)
	}

	// Print errors first
	printViolationGroup("Errors", bySeverity[models.SeverityError], "✗")
	printViolationGroup("Warnings", bySeverity[models.SeverityWarning], "⚠")
	printViolationGroup("Info", bySeverity[models.SeverityInfo], "ℹ")

	// Print summary
	fmt.Printf("\nSummary:\n")
	fmt.Printf("  Total:       %d violations\n", result.Summary.Total)
	fmt.Printf("  Errors:      %d\n", result.Summary.BySeverity[models.SeverityError])
	fmt.Printf("  Warnings:    %d\n", result.Summary.BySeverity[models.SeverityWarning])
	fmt.Printf("  Info:        %d\n", result.Summary.BySeverity[models.SeverityInfo])
	fmt.Printf("  Auto-fixable: %d\n", result.Summary.AutoFixable)

	if result.Summary.AutoFixable > 0 {
		fmt.Printf("\nRun with --fix to automatically fix %d violations.\n", result.Summary.AutoFixable)
	}

	// Return error if there are errors
	if result.Summary.BySeverity[models.SeverityError] > 0 {
		return fmt.Errorf("validation failed with %d errors", result.Summary.BySeverity[models.SeverityError])
	}

	return nil
}

func printViolationGroup(title string, violations []models.StyleViolation, icon string) {
	if len(violations) == 0 {
		return
	}

	fmt.Printf("%s (%d):\n", title, len(violations))
	for _, v := range violations {
		location := fmt.Sprintf("%d", v.Line)
		if v.Column > 0 {
			location = fmt.Sprintf("%d:%d", v.Line, v.Column)
		}

		fixable := ""
		if v.AutoFixable {
			fixable = " [auto-fixable]"
		}

		fmt.Printf("  %s %s: %s%s\n", icon, location, v.Message, fixable)

		if v.Suggestion != "" && !strings.Contains(v.Suggestion, "\n") {
			fmt.Printf("      → %s\n", v.Suggestion)
		}
	}
	fmt.Println()
}

func outputAutoFixText(result *services.AutoFixResult) error {
	if result.FixedCount == 0 && result.SkippedCount == 0 {
		fmt.Printf("✓ %s: No violations to fix\n", result.DocumentPath)
		return nil
	}

	action := "Fixed"
	if !result.Modified {
		action = "Would fix"
	}

	fmt.Printf("%s in %s:\n", action, result.DocumentPath)
	fmt.Printf("  %s: %d violations\n", action, result.FixedCount)
	fmt.Printf("  Skipped: %d violations (not auto-fixable)\n", result.SkippedCount)

	if len(result.Remaining) > 0 {
		fmt.Printf("\nRemaining violations:\n")
		for _, v := range result.Remaining {
			fmt.Printf("  Line %d: %s (%s)\n", v.Line, v.Message, v.RuleID)
		}
	}

	if result.Modified {
		fmt.Printf("\n✓ Document updated successfully\n")
	} else if result.FixedCount > 0 {
		fmt.Printf("\nRun without --dry-run to apply fixes.\n")
	}

	return nil
}
