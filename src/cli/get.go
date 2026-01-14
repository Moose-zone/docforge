package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/docforge/research/pkg/research"
)

var getCmd = &cobra.Command{
	Use:   "get <artifact-id>",
	Short: "Get a research artifact by ID",
	Long:  `Retrieve a research artifact by its ID and display its details.`,
	Example: `  # Get artifact details
  docforge-research get art-a1b2c3d4

  # Get as JSON
  docforge-research get art-a1b2c3d4 --output json`,
	Args: cobra.ExactArgs(1),
	RunE: runGet,
}

func init() {
	rootCmd.AddCommand(getCmd)
}

func runGet(cmd *cobra.Command, args []string) error {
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

	// Get artifact
	artifact, err := client.GetArtifact(ctx, artifactID)
	if err != nil {
		return fmt.Errorf("failed to get artifact: %w", err)
	}

	// Output result
	if GetOutputFormat() == "json" {
		return formatter.Print(artifact)
	}

	// Text output
	fmt.Printf("ID:            %s\n", artifact.ID)
	fmt.Printf("Title:         %s\n", artifact.Title)
	fmt.Printf("Status:        %s\n", artifact.ContentStatus)
	fmt.Printf("Source Type:   %s\n", artifact.SourceRef.SourceType)
	if artifact.SourceRef.URL != "" {
		fmt.Printf("Source URL:    %s\n", artifact.SourceRef.URL)
	}
	if artifact.SourceRef.FilePath != "" {
		fmt.Printf("Source File:   %s\n", artifact.SourceRef.FilePath)
	}
	fmt.Printf("Confidence:    %s\n", artifact.Confidence)
	fmt.Printf("Tags:          %v\n", artifact.Tags)
	fmt.Printf("Version:       %d\n", artifact.Version)
	fmt.Printf("Created:       %s\n", artifact.CreatedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("Modified:      %s\n", artifact.ModifiedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("Retrieved:     %s\n", artifact.RetrievalDate.Format("2006-01-02 15:04:05"))

	if artifact.ContentStatus == "deleted" && artifact.DeletedAt != nil {
		fmt.Printf("Deleted:       %s\n", artifact.DeletedAt.Format("2006-01-02 15:04:05"))
	}

	if artifact.Content != "" {
		fmt.Println("\n--- Content ---")
		content := artifact.Content
		if len(content) > 500 && !IsVerbose() {
			content = content[:500] + "\n... (use --verbose to see full content)"
		}
		fmt.Println(content)
	}

	return nil
}
