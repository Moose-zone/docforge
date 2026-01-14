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
	coverageThreshold   float64
	coverageInherited   bool
	coverageShowDetails bool
)

var coverageCmd = &cobra.Command{
	Use:   "coverage <document>",
	Short: "Report research coverage for a document",
	Long: `Generate a research coverage report for a document.

This command analyzes a document's sections and reports which sections have
linked research artifacts and which are uncovered. Coverage can be:

  - Direct: Section has its own linked research artifacts
  - Inherited: Section inherits coverage from a parent section
  - None: Section has no research coverage

Examples:
  # Generate coverage report
  docforge-research coverage docs/design.md

  # Set a minimum threshold
  docforge-research coverage docs/design.md --threshold 80

  # Include inherited coverage
  docforge-research coverage docs/design.md --inherited

  # Show detailed section breakdown
  docforge-research coverage docs/design.md --details

  # Output as JSON
  docforge-research coverage docs/design.md -o json`,
	Args: cobra.ExactArgs(1),
	RunE: runCoverage,
}

func init() {
	rootCmd.AddCommand(coverageCmd)

	coverageCmd.Flags().Float64VarP(&coverageThreshold, "threshold", "t", 0, "Minimum coverage threshold percentage (0-100)")
	coverageCmd.Flags().BoolVarP(&coverageInherited, "inherited", "i", true, "Include inherited coverage from parent sections")
	coverageCmd.Flags().BoolVarP(&coverageShowDetails, "details", "d", false, "Show detailed section breakdown")
}

func runCoverage(cmd *cobra.Command, args []string) error {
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
	svc := services.NewCoverageService(GetBaseDir(), logger).
		WithLinkStore(linkStore).
		WithArtifactStore(artifactStore).
		WithQualityStore(qualityStore)

	opts := &services.CoverageOptions{
		IncludeInherited: coverageInherited,
	}

	if coverageThreshold > 0 {
		opts.Threshold = &coverageThreshold
	}

	report, err := svc.GetCoverage(ctx, documentPath, opts)
	if err != nil {
		return fmt.Errorf("failed to generate coverage report: %w", err)
	}

	if GetOutputFormat() == "json" {
		return NewOutputFormatter("json").Print(report)
	}

	return outputCoverageText(report)
}

func outputCoverageText(report *models.CoverageReport) error {
	fmt.Printf("Coverage Report: %s\n", report.DocumentPath)
	fmt.Printf("Report ID: %s\n", report.ID)
	fmt.Printf("Generated: %s\n", report.GeneratedAt.Format("2006-01-02 15:04:05"))
	fmt.Println()

	// Coverage bar
	coverageEmoji := getCoverageEmoji(report.CoveragePercentage)
	fmt.Printf("Coverage: %s %.1f%%\n", coverageEmoji, report.CoveragePercentage)
	fmt.Printf("  %s\n", getCoverageBar(report.CoveragePercentage))
	fmt.Println()

	// Summary
	fmt.Printf("Sections: %d total\n", report.TotalSections)
	fmt.Printf("  Covered:   %d\n", report.CoveredSections)
	fmt.Printf("    Direct:    %d\n", report.DirectCoverageCount())
	fmt.Printf("    Inherited: %d\n", report.InheritedCoverageCount())
	fmt.Printf("  Uncovered: %d\n", len(report.UncoveredSections))
	fmt.Println()

	// Threshold check
	if report.Threshold != nil {
		if report.ThresholdMet {
			fmt.Printf("✓ Meets threshold of %.0f%%\n", *report.Threshold)
		} else {
			fmt.Printf("✗ Below threshold of %.0f%% (need %.1f%% more)\n",
				*report.Threshold, *report.Threshold-report.CoveragePercentage)
		}
		fmt.Println()
	}

	// Uncovered sections
	if len(report.UncoveredSections) > 0 {
		fmt.Println("Uncovered Sections:")
		for _, section := range report.UncoveredSections {
			fmt.Printf("  ○ %s\n", section)
		}
		fmt.Println()
	}

	// Detailed breakdown
	if coverageShowDetails && len(report.SectionDetails) > 0 {
		fmt.Println("Section Details:")
		for _, section := range report.SectionDetails {
			icon := getCoverageIcon(section.CoverageSource)
			indent := ""
			for i := 1; i < section.Depth; i++ {
				indent += "  "
			}

			artifactInfo := ""
			if section.LinkedArtifactCount > 0 {
				artifactInfo = fmt.Sprintf(" (%d artifacts)", section.LinkedArtifactCount)
			}

			sourceInfo := ""
			if section.CoverageSource == models.CoverageSourceInherited {
				sourceInfo = " [inherited]"
			}

			fmt.Printf("  %s%s %s%s%s\n", indent, icon, section.SectionRef, artifactInfo, sourceInfo)

			// Show linked artifact details with quality scores
			for _, artifact := range section.LinkedArtifacts {
				qualityStr := "not assessed"
				if artifact.QualityScore != nil {
					qualityStr = fmt.Sprintf("%.2f", *artifact.QualityScore)
				}
				fmt.Printf("  %s    %s \"%s\" (quality: %s)\n", indent, artifact.ArtifactID, artifact.Title, qualityStr)
			}
		}
		fmt.Println()
	}

	// Suggestions
	if len(report.UncoveredSections) > 0 {
		fmt.Println("To improve coverage:")
		fmt.Println("  Link research artifacts to uncovered sections using:")
		fmt.Println("  docforge-research link <artifact-id> <document> --section \"<section-ref>\"")
	}

	return nil
}

func getCoverageEmoji(percentage float64) string {
	switch {
	case percentage >= 90:
		return "✓"
	case percentage >= 70:
		return "⚠"
	case percentage >= 50:
		return "○"
	default:
		return "✗"
	}
}

func getCoverageBar(percentage float64) string {
	width := 40
	filled := int(percentage * float64(width) / 100)
	if filled > width {
		filled = width
	}

	bar := ""
	for i := 0; i < filled; i++ {
		bar += "█"
	}
	for i := filled; i < width; i++ {
		bar += "░"
	}

	return bar
}

func getCoverageIcon(source models.CoverageSource) string {
	switch source {
	case models.CoverageSourceDirect:
		return "●"
	case models.CoverageSourceInherited:
		return "◐"
	case models.CoverageSourceNone:
		return "○"
	default:
		return "?"
	}
}
