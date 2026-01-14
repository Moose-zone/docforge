package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/docforge/research/pkg/research"
	"github.com/docforge/research/src/models"
)

var (
	updateTitle      string
	updateContent    string
	updateConfidence string
	updateTags       []string
	updateReason     string
)

var updateCmd = &cobra.Command{
	Use:   "update <artifact-id>",
	Short: "Update a research artifact",
	Long: `Update an existing research artifact.

A version snapshot is automatically created before the update,
preserving the full history for drift detection.`,
	Example: `  # Update title
  docforge-research update art-a1b2c3d4 --title "New Title"

  # Update content
  docforge-research update art-a1b2c3d4 --content "Updated content..."

  # Update with reason
  docforge-research update art-a1b2c3d4 --title "New Title" --reason "Corrected typos"`,
	Args: cobra.ExactArgs(1),
	RunE: runUpdate,
}

func init() {
	rootCmd.AddCommand(updateCmd)

	updateCmd.Flags().StringVar(&updateTitle, "title", "", "New title")
	updateCmd.Flags().StringVar(&updateContent, "content", "", "New content")
	updateCmd.Flags().StringVar(&updateConfidence, "confidence", "", "New confidence level: high, medium, low")
	updateCmd.Flags().StringSliceVar(&updateTags, "tags", nil, "New tags (replaces existing)")
	updateCmd.Flags().StringVar(&updateReason, "reason", "", "Reason for the update")
}

func runUpdate(cmd *cobra.Command, args []string) error {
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

	// Build update input
	input := research.UpdateArtifactInput{
		ChangeReason: updateReason,
	}

	if updateTitle != "" {
		input.Title = &updateTitle
	}
	if updateContent != "" {
		input.Content = &updateContent
	}
	if updateConfidence != "" {
		conf := models.ConfidenceLevel(updateConfidence)
		if !conf.IsValid() {
			return fmt.Errorf("invalid confidence level: %s", updateConfidence)
		}
		input.Confidence = &conf
	}
	if len(updateTags) > 0 {
		input.Tags = updateTags
	}

	// Check that at least one update field is specified
	if input.Title == nil && input.Content == nil && input.Confidence == nil && input.Tags == nil {
		return fmt.Errorf("no updates specified (use --title, --content, --confidence, or --tags)")
	}

	// Update artifact
	artifact, err := client.UpdateArtifact(ctx, artifactID, input)
	if err != nil {
		return fmt.Errorf("failed to update artifact: %w", err)
	}

	// Output result
	if GetOutputFormat() == "json" {
		return formatter.Print(artifact)
	}

	formatter.PrintSuccess(fmt.Sprintf("Updated artifact: %s (now v%d)", artifact.ID, artifact.Version))
	return nil
}
