package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/docforge/research/pkg/research"
)

var deleteCmd = &cobra.Command{
	Use:   "delete <artifact-id>",
	Short: "Delete a research artifact",
	Long: `Soft-delete a research artifact.

The artifact is marked as deleted but preserved in storage.
Document lineage links remain intact for audit purposes.`,
	Example: `  # Delete an artifact
  docforge-research delete art-a1b2c3d4`,
	Args: cobra.ExactArgs(1),
	RunE: runDelete,
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}

func runDelete(cmd *cobra.Command, args []string) error {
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

	// Delete artifact
	artifact, err := client.DeleteArtifact(ctx, artifactID)
	if err != nil {
		return fmt.Errorf("failed to delete artifact: %w", err)
	}

	// Output result
	if GetOutputFormat() == "json" {
		return formatter.Print(artifact)
	}

	formatter.PrintSuccess(fmt.Sprintf("Deleted artifact: %s", artifact.ID))
	return nil
}
