package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/docforge/research/pkg/research"
)

var infoCmd = &cobra.Command{
	Use:   "info",
	Short: "Show research library information",
	Long:  `Display statistics and information about the research library.`,
	Example: `  # Show library info
  docforge-research info

  # Show as JSON
  docforge-research info --output json`,
	RunE: runInfo,
}

func init() {
	rootCmd.AddCommand(infoCmd)
}

func runInfo(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	formatter := NewOutputFormatter(GetOutputFormat())

	// Create client
	client, err := research.NewClient(ctx, research.WithBaseDir(GetBaseDir()))
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}
	defer client.Close(ctx)

	// Check if initialized
	if !client.IsInitialized() {
		return fmt.Errorf("research library not initialized (run 'init' first)")
	}

	// Get corpus info
	info, err := client.GetCorpusInfo(ctx)
	if err != nil {
		return fmt.Errorf("failed to get info: %w", err)
	}

	// Output result
	if GetOutputFormat() == "json" {
		return formatter.Print(info)
	}

	fmt.Println("Research Library Info")
	fmt.Println("=====================")
	fmt.Printf("Storage: %s\n\n", info.StoragePath)

	fmt.Println("Artifacts")
	fmt.Printf("  Total:     %d\n", info.ArtifactCount)
	fmt.Printf("  Complete:  %d\n", info.CompleteCount)
	fmt.Printf("  Pending:   %d\n", info.PendingCount)
	fmt.Printf("  Deleted:   %d\n", info.DeletedCount)

	if len(info.SourceTypeCounts) > 0 {
		fmt.Println("\nBy Source Type")
		for sourceType, count := range info.SourceTypeCounts {
			fmt.Printf("  %-12s %d\n", sourceType+":", count)
		}
	}

	if len(info.ConfidenceCounts) > 0 {
		fmt.Println("\nBy Confidence")
		for confidence, count := range info.ConfidenceCounts {
			fmt.Printf("  %-12s %d\n", confidence+":", count)
		}
	}

	fmt.Println("\nVersions & Links")
	fmt.Printf("  Versions:  %d\n", info.VersionCount)
	fmt.Printf("  Links:     %d\n", info.LinkCount)
	if info.LinksWithDrift > 0 {
		fmt.Printf("  With Drift: %d ⚠️\n", info.LinksWithDrift)
	}

	if info.OldestArtifact != nil && info.NewestArtifact != nil {
		fmt.Println("\nTimeline")
		fmt.Printf("  Oldest:    %s\n", info.OldestArtifact.Format("2006-01-02"))
		fmt.Printf("  Newest:    %s\n", info.NewestArtifact.Format("2006-01-02"))
	}

	return nil
}
