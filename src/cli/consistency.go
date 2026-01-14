package cli

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/services"
	"github.com/docforge/research/src/storage"
	"github.com/spf13/cobra"
)

var (
	consistencySections   []string
	consistencyProvider   string
	consistencyModel      string
)

var consistencyCmd = &cobra.Command{
	Use:   "consistency <document>",
	Short: "Check document consistency against linked research",
	Long: `Check document sections for consistency with linked research artifacts.

This command uses an LLM to analyze each section of the document and compare
it against the linked research artifacts. It identifies:

  - Contradictions: Claims that conflict with research
  - Outdated information: Content superseded by newer research
  - Unsupported claims: Statements not backed by linked research
  - Conflicts: Cases where research sources disagree

The consistency check requires:
  1. Research artifacts linked to document sections (use 'dfr link' command)
  2. An LLM API key (ANTHROPIC_API_KEY or OPENAI_API_KEY)

Examples:
  # Check document consistency
  docforge-research consistency docs/design.md

  # Check specific sections only
  docforge-research consistency docs/design.md --sections "## Architecture,## Performance"

  # Use a specific LLM provider
  docforge-research consistency docs/design.md --provider openai --model gpt-4o

  # Output as JSON
  docforge-research consistency docs/design.md -o json`,
	Args: cobra.ExactArgs(1),
	RunE: runConsistency,
}

func init() {
	rootCmd.AddCommand(consistencyCmd)

	consistencyCmd.Flags().StringSliceVarP(&consistencySections, "sections", "s", nil, "Specific sections to check (comma-separated)")
	consistencyCmd.Flags().StringVarP(&consistencyProvider, "provider", "p", "", "LLM provider (anthropic, openai)")
	consistencyCmd.Flags().StringVarP(&consistencyModel, "model", "m", "", "LLM model to use")
}

func runConsistency(cmd *cobra.Command, args []string) error {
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

	// Create storage
	paths := storage.NewPaths(GetBaseDir())
	linkStore := storage.NewFileLinkStore(paths)
	artifactStore := storage.NewFileArtifactStore(paths)
	qualityStore := storage.NewFileQualityScoreStore(paths)

	// Create service with stores
	svc, err := services.NewConsistencyService(GetBaseDir(), logger)
	if err != nil {
		return fmt.Errorf("failed to create consistency service: %w", err)
	}
	svc.WithStores(artifactStore, linkStore).WithQualityStore(qualityStore)

	opts := &services.ConsistencyCheckOptions{
		Sections:    consistencySections,
		LLMProvider: consistencyProvider,
		Model:       consistencyModel,
	}

	report, err := svc.Check(ctx, documentPath, opts)
	if err != nil {
		return err
	}

	if GetOutputFormat() == "json" {
		return NewOutputFormatter("json").Print(report)
	}

	return outputConsistencyText(report)
}

func outputConsistencyText(report *models.ConsistencyReport) error {
	fmt.Printf("Consistency Report: %s\n", report.DocumentPath)
	fmt.Printf("Report ID: %s\n", report.ID)
	fmt.Printf("Checked at: %s\n", report.CheckedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("LLM: %s (%s)\n", report.LLMProvider, report.ModelUsed)
	fmt.Println()

	// Overall score
	scoreEmoji := getScoreEmoji(report.OverallScore)
	fmt.Printf("Overall Score: %s %.0f%%\n", scoreEmoji, report.OverallScore*100)
	fmt.Println()

	// Summary
	fmt.Printf("Sections: %d total\n", len(report.Sections))
	fmt.Printf("  Consistent:   %d\n", report.ConsistentSections())
	fmt.Printf("  With Issues:  %d\n", report.SectionsWithIssues())
	fmt.Printf("  Uncovered:    %d\n", report.UncoveredSections())
	fmt.Println()

	// Section details
	if len(report.Sections) > 0 {
		fmt.Println("Section Details:")
		fmt.Println()

		for _, section := range report.Sections {
			statusIcon := getStatusIcon(section.Status)
			fmt.Printf("  %s %s (%.0f%%)\n", statusIcon, section.SectionRef, section.ConsistencyScore*100)

			if len(section.LinkedArtifactDetails) > 0 {
				fmt.Printf("      Linked: %d artifacts\n", len(section.LinkedArtifactDetails))
				for _, artifact := range section.LinkedArtifactDetails {
					qualityStr := "not assessed"
					if artifact.QualityScore != nil {
						qualityStr = fmt.Sprintf("%.2f", *artifact.QualityScore)
					}
					fmt.Printf("        %s \"%s\" (quality: %s)\n", artifact.ArtifactID, artifact.Title, qualityStr)
				}
			} else if len(section.LinkedArtifacts) > 0 {
				fmt.Printf("      Linked: %d artifacts\n", len(section.LinkedArtifacts))
			} else {
				fmt.Printf("      No linked research\n")
			}

			for _, issue := range section.Issues {
				severityIcon := getSeverityIcon(issue.Severity)
				fmt.Printf("      %s [%s] %s\n", severityIcon, issue.Type, issue.Explanation)

				if issue.DocumentExcerpt != "" {
					excerpt := truncate(issue.DocumentExcerpt, 80)
					fmt.Printf("          Doc: \"%s\"\n", excerpt)
				}
				if issue.ResearchExcerpt != "" {
					excerpt := truncate(issue.ResearchExcerpt, 80)
					fmt.Printf("          Res: \"%s\"\n", excerpt)
				}
			}
			fmt.Println()
		}
	}

	// Total issues
	totalIssues := report.TotalIssues()
	if totalIssues > 0 {
		fmt.Printf("Total Issues: %d\n", totalIssues)
	}

	return nil
}

func getScoreEmoji(score float64) string {
	switch {
	case score >= 0.9:
		return "✓"
	case score >= 0.7:
		return "⚠"
	default:
		return "✗"
	}
}

func getStatusIcon(status models.ConsistencyStatus) string {
	switch status {
	case models.ConsistencyStatusConsistent:
		return "✓"
	case models.ConsistencyStatusWarning:
		return "⚠"
	case models.ConsistencyStatusInconsistent:
		return "✗"
	case models.ConsistencyStatusUncovered:
		return "○"
	default:
		return "?"
	}
}

func getSeverityIcon(severity models.Severity) string {
	switch severity {
	case models.SeverityError:
		return "✗"
	case models.SeverityWarning:
		return "⚠"
	case models.SeverityInfo:
		return "ℹ"
	default:
		return "•"
	}
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
