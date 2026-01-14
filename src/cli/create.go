package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/docforge/research/pkg/research"
	"github.com/docforge/research/src/models"
)

var (
	createTitle      string
	createContent    string
	createSourceType string
	createURL        string
	createFilePath   string
	createConfidence string
	createTags       []string
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new research artifact",
	Long: `Create a new research artifact from a source.

Sources can be:
  - web: A URL that will be fetched
  - document: A local file path
  - interview: Manual entry (use --content)
  - observation: Manual entry (use --content)

If content cannot be fetched, a pending artifact is created.`,
	Example: `  # Create from URL
  docforge-research create --title "API Documentation" --source-type web --url https://example.com/docs

  # Create from file
  docforge-research create --title "Meeting Notes" --source-type document --file ./notes.md

  # Create with manual content
  docforge-research create --title "User Interview" --source-type interview --content "Key insights..."

  # Create with tags and confidence
  docforge-research create --title "Research" --source-type web --url https://... --tags research,api --confidence high`,
	RunE: runCreate,
}

func init() {
	rootCmd.AddCommand(createCmd)

	createCmd.Flags().StringVar(&createTitle, "title", "", "Title for the artifact (required)")
	createCmd.Flags().StringVar(&createContent, "content", "", "Manual content (optional, skips fetch)")
	createCmd.Flags().StringVar(&createSourceType, "source-type", "", "Source type: web, document, interview, observation (required)")
	createCmd.Flags().StringVar(&createURL, "url", "", "URL for web sources")
	createCmd.Flags().StringVar(&createFilePath, "file", "", "File path for document sources")
	createCmd.Flags().StringVar(&createConfidence, "confidence", "medium", "Confidence level: high, medium, low")
	createCmd.Flags().StringSliceVar(&createTags, "tags", nil, "Tags for categorization (comma-separated)")

	createCmd.MarkFlagRequired("title")
	createCmd.MarkFlagRequired("source-type")
}

func runCreate(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	formatter := NewOutputFormatter(GetOutputFormat())

	// Validate source type
	sourceType := models.SourceType(createSourceType)
	if !sourceType.IsValid() {
		return fmt.Errorf("invalid source type: %s (use: web, document, interview, observation)", createSourceType)
	}

	// Validate confidence
	confidence := models.ConfidenceLevel(createConfidence)
	if !confidence.IsValid() {
		return fmt.Errorf("invalid confidence level: %s (use: high, medium, low)", createConfidence)
	}

	// Create client
	client, err := research.NewClient(ctx, research.WithBaseDir(GetBaseDir()))
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}
	defer client.Close(ctx)

	// Ensure storage is initialized
	if !client.IsInitialized() {
		if err := client.Initialize(ctx); err != nil {
			return fmt.Errorf("failed to initialize storage: %w", err)
		}
	}

	// Create artifact
	input := research.CreateArtifactInput{
		Title:      createTitle,
		Content:    createContent,
		SourceType: sourceType,
		URL:        createURL,
		FilePath:   createFilePath,
		Confidence: confidence,
		Tags:       createTags,
	}

	artifact, err := client.CreateArtifact(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to create artifact: %w", err)
	}

	// Output result
	if GetOutputFormat() == "json" {
		return formatter.Print(artifact)
	}

	formatter.PrintSuccess(fmt.Sprintf("Created artifact: %s", artifact.ID))
	printArtifactSummary(ctx, formatter, artifact)
	return nil
}

func printArtifactSummary(ctx context.Context, f *OutputFormatter, a *models.Artifact) {
	fmt.Printf("  ID:         %s\n", a.ID)
	fmt.Printf("  Title:      %s\n", a.Title)
	fmt.Printf("  Status:     %s\n", a.ContentStatus)
	fmt.Printf("  Source:     %s\n", a.SourceRef.SourceType)
	fmt.Printf("  Confidence: %s\n", a.Confidence)
	if len(a.Tags) > 0 {
		fmt.Printf("  Tags:       %v\n", a.Tags)
	}
	fmt.Printf("  Version:    %d\n", a.Version)
}
