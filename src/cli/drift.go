package cli

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/services"
	"github.com/spf13/cobra"
)

var (
	driftDocument    string
	driftArtifact    string
	driftAcknowledge string
	driftClear       bool
	driftShowAll     bool
)

var driftCmd = &cobra.Command{
	Use:   "drift",
	Short: "Detect and manage research drift",
	Long: `Detect when linked research artifacts have been updated but documents haven't.

Drift occurs when a research artifact is updated to a new version, but the
documents that link to it haven't been reviewed or updated to reflect any
changes. This command helps track and manage such drift.

Examples:
  # Check for drift across all linked documents
  docforge-research drift

  # Check drift for a specific document
  docforge-research drift --document docs/design.md

  # Check drift for a specific artifact
  docforge-research drift --artifact art-12345678

  # Acknowledge drift (mark as reviewed)
  docforge-research drift --acknowledge lnk-abcd1234

  # Show all drift including acknowledged
  docforge-research drift --all

  # Clear acknowledged drift records
  docforge-research drift --clear`,
	RunE: runDrift,
}

func init() {
	rootCmd.AddCommand(driftCmd)

	driftCmd.Flags().StringVarP(&driftDocument, "document", "d", "", "Filter to specific document path")
	driftCmd.Flags().StringVarP(&driftArtifact, "artifact", "a", "", "Filter to specific artifact ID")
	driftCmd.Flags().StringVar(&driftAcknowledge, "acknowledge", "", "Acknowledge drift for link ID")
	driftCmd.Flags().BoolVar(&driftClear, "clear", false, "Clear acknowledged drift records")
	driftCmd.Flags().BoolVar(&driftShowAll, "all", false, "Show all drift including acknowledged")
}

func runDrift(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()

	// Create logger
	var logger *slog.Logger
	if IsVerbose() {
		logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug}))
	} else {
		logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	}

	// Create service
	svc := services.NewDriftService(GetBaseDir(), logger)

	// Handle acknowledge
	if driftAcknowledge != "" {
		if err := svc.Acknowledge(ctx, driftAcknowledge, "cli-user"); err != nil {
			return fmt.Errorf("failed to acknowledge drift: %w", err)
		}
		fmt.Printf("✓ Acknowledged drift for link %s\n", driftAcknowledge)
		return nil
	}

	// Handle clear
	if driftClear {
		if err := svc.ClearAcknowledged(ctx); err != nil {
			return fmt.Errorf("failed to clear acknowledged drift: %w", err)
		}
		fmt.Println("✓ Cleared acknowledged drift records")
		return nil
	}

	// Get drift status
	status, err := svc.GetStatus(ctx)
	if err != nil {
		return fmt.Errorf("failed to get drift status: %w", err)
	}

	// Get records based on filters
	var records []models.DriftRecord
	if driftDocument != "" {
		records, err = svc.GetByDocument(ctx, driftDocument)
	} else if driftArtifact != "" {
		records, err = svc.GetByArtifact(ctx, driftArtifact)
	} else {
		if driftShowAll {
			driftRecords, err := svc.GetUnacknowledged(ctx)
			if err == nil {
				records = driftRecords
			}
		} else {
			records, err = svc.GetUnacknowledged(ctx)
		}
	}
	if err != nil {
		return fmt.Errorf("failed to get drift records: %w", err)
	}

	// Filter by acknowledged if not showing all
	if !driftShowAll {
		var unack []models.DriftRecord
		for _, r := range records {
			if !r.IsAcknowledged() {
				unack = append(unack, r)
			}
		}
		records = unack
	}

	if GetOutputFormat() == "json" {
		return NewOutputFormatter("json").Print(map[string]interface{}{
			"status":  status,
			"records": records,
		})
	}

	return outputDriftText(status, records)
}

func outputDriftText(status *services.DriftStatus, records []models.DriftRecord) error {
	fmt.Println("Research Drift Status")
	fmt.Println()

	// Summary
	if status.TotalDrift == 0 {
		fmt.Println("✓ No drift detected - all documents are up to date")
		return nil
	}

	fmt.Printf("Total Drift Records:    %d\n", status.TotalDrift)
	fmt.Printf("  Unacknowledged:       %d\n", status.UnacknowledgedDrift)
	fmt.Printf("  Acknowledged:         %d\n", status.AcknowledgedDrift)
	fmt.Println()

	if len(status.AffectedDocuments) > 0 {
		fmt.Printf("Affected Documents: %d\n", len(status.AffectedDocuments))
		for _, doc := range status.AffectedDocuments {
			fmt.Printf("  - %s\n", doc)
		}
		fmt.Println()
	}

	if len(status.AffectedArtifacts) > 0 {
		fmt.Printf("Affected Artifacts: %d\n", len(status.AffectedArtifacts))
		for _, art := range status.AffectedArtifacts {
			fmt.Printf("  - %s\n", art)
		}
		fmt.Println()
	}

	// Drift records
	if len(records) > 0 {
		fmt.Println("Drift Records:")
		fmt.Println()

		for _, r := range records {
			icon := "⚠"
			if r.IsAcknowledged() {
				icon = "✓"
			}

			age := formatAge(r.Age())

			fmt.Printf("  %s Link: %s\n", icon, r.LinkID)
			fmt.Printf("      Document: %s\n", r.DocumentPath)
			if r.SectionRef != "" {
				fmt.Printf("      Section:  %s\n", r.SectionRef)
			}
			fmt.Printf("      Artifact: %s (v%d)\n", r.ArtifactID, r.ArtifactVersion)
			fmt.Printf("      Detected: %s ago\n", age)

			if r.IsAcknowledged() {
				fmt.Printf("      Acknowledged by: %s\n", r.AcknowledgedBy)
			}
			fmt.Println()
		}
	}

	// Suggestions
	if status.UnacknowledgedDrift > 0 {
		fmt.Println("To acknowledge drift after review:")
		fmt.Println("  docforge-research drift --acknowledge <link-id>")
	}

	return nil
}

func formatAge(d time.Duration) string {
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%d seconds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%d minutes", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%d hours", int(d.Hours()))
	default:
		return fmt.Sprintf("%d days", int(d.Hours()/24))
	}
}
