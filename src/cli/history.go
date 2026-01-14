package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/docforge/research/pkg/research"
)

var historyCmd = &cobra.Command{
	Use:   "history <artifact-id>",
	Short: "Show version history for an artifact",
	Long:  `Display the full version history of a research artifact.`,
	Example: `  # Show version history
  docforge-research history art-a1b2c3d4`,
	Args: cobra.ExactArgs(1),
	RunE: runHistory,
}

func init() {
	rootCmd.AddCommand(historyCmd)
}

func runHistory(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	formatter := NewOutputFormatter(GetOutputFormat())
	artifactID := args[0]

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

	// Get version history
	versions, err := client.GetVersionHistory(ctx, artifactID)
	if err != nil {
		return fmt.Errorf("failed to get version history: %w", err)
	}

	// Output result
	if GetOutputFormat() == "json" {
		return formatter.Print(versions)
	}

	if len(versions) == 0 {
		fmt.Printf("No version history for artifact %s\n", artifactID)
		fmt.Println("(History is created when artifacts are updated)")
		return nil
	}

	fmt.Printf("Version history for %s (%d version(s)):\n\n", artifactID, len(versions))

	for _, v := range versions {
		fmt.Printf("Version %d\n", v.Version)
		fmt.Printf("  Title:   %s\n", v.Title)
		fmt.Printf("  Date:    %s\n", v.CreatedAt.Format("2006-01-02 15:04:05"))
		if v.ChangeReason != "" {
			fmt.Printf("  Reason:  %s\n", v.ChangeReason)
		}
		fmt.Println()
	}

	return nil
}
