package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/docforge/research/pkg/research"
)

var retryFetchCmd = &cobra.Command{
	Use:   "retry-fetch <artifact-id>",
	Short: "Retry fetching content for a pending artifact",
	Long: `Retry fetching content for an artifact with pending status.

This is useful when the initial fetch failed due to network issues
or temporary unavailability of the source.`,
	Example: `  # Retry fetch for a pending artifact
  docforge-research retry-fetch art-a1b2c3d4`,
	Args: cobra.ExactArgs(1),
	RunE: runRetryFetch,
}

func init() {
	rootCmd.AddCommand(retryFetchCmd)
}

func runRetryFetch(cmd *cobra.Command, args []string) error {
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

	// Retry fetch
	artifact, err := client.RetryFetch(ctx, artifactID)
	if err != nil {
		formatter.PrintWarning(fmt.Sprintf("Fetch failed: %s", err.Error()))
		fmt.Printf("Artifact %s remains in pending status\n", artifactID)
		return nil // Don't fail the command, just report
	}

	// Output result
	if GetOutputFormat() == "json" {
		return formatter.Print(artifact)
	}

	if artifact.ContentStatus == "complete" {
		formatter.PrintSuccess(fmt.Sprintf("Successfully fetched content for %s", artifactID))
		fmt.Printf("  Content length: %d bytes\n", len(artifact.Content))
	} else {
		formatter.PrintInfo(fmt.Sprintf("Artifact %s status: %s", artifactID, artifact.ContentStatus))
	}

	return nil
}
