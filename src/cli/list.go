package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/docforge/research/pkg/research"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all research artifacts",
	Long:  `List all research artifact IDs in the library.`,
	Example: `  # List all artifacts
  docforge-research list

  # List as JSON
  docforge-research list --output json`,
	RunE: runList,
}

func init() {
	rootCmd.AddCommand(listCmd)
}

func runList(cmd *cobra.Command, args []string) error {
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

	// List artifacts
	ids, err := client.ListArtifacts(ctx)
	if err != nil {
		return fmt.Errorf("failed to list artifacts: %w", err)
	}

	// Output result
	if GetOutputFormat() == "json" {
		return formatter.Print(map[string]interface{}{
			"artifacts": ids,
			"count":     len(ids),
		})
	}

	if len(ids) == 0 {
		fmt.Println("No artifacts found")
		return nil
	}

	fmt.Printf("Found %d artifact(s):\n", len(ids))
	for _, id := range ids {
		fmt.Printf("  %s\n", id)
	}

	return nil
}
