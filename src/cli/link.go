package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/docforge/research/pkg/research"
	"github.com/docforge/research/src/models"
)

var (
	linkArtifactID string
	linkDocumentID string
	linkSection    string
	linkType       string
	linkNotes      string
)

var linkCmd = &cobra.Command{
	Use:   "link",
	Short: "Link an artifact to a document",
	Long: `Create a link between a research artifact and a document section.

Link types:
  - supports: The artifact supports the document claim
  - contradicts: The artifact contradicts the document claim
  - related: The artifact is related to the document section`,
	Example: `  # Link artifact to document
  docforge-research link --artifact art-a1b2c3d4 --document doc-123 --section "Introduction"

  # Link with type and notes
  docforge-research link --artifact art-a1b2c3d4 --document doc-123 --type supports --notes "Key evidence"`,
	RunE: runLink,
}

func init() {
	rootCmd.AddCommand(linkCmd)

	linkCmd.Flags().StringVar(&linkArtifactID, "artifact", "", "Artifact ID to link (required)")
	linkCmd.Flags().StringVar(&linkDocumentID, "document", "", "Document ID to link to (required)")
	linkCmd.Flags().StringVar(&linkSection, "section", "", "Document section reference")
	linkCmd.Flags().StringVar(&linkType, "type", "supports", "Link type: supports, contradicts, related")
	linkCmd.Flags().StringVar(&linkNotes, "notes", "", "Notes about the link")

	linkCmd.MarkFlagRequired("artifact")
	linkCmd.MarkFlagRequired("document")
}

func runLink(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	formatter := NewOutputFormatter(GetOutputFormat())

	// Validate link type
	lt := models.LinkType(linkType)
	if !lt.IsValid() {
		return fmt.Errorf("invalid link type: %s (use: supports, contradicts, related)", linkType)
	}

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

	// Create link
	input := research.LinkInput{
		ArtifactID:      linkArtifactID,
		DocumentID:      linkDocumentID,
		DocumentSection: linkSection,
		LinkType:        lt,
		Notes:           linkNotes,
	}

	link, err := client.LinkToDocument(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to create link: %w", err)
	}

	// Output result
	if GetOutputFormat() == "json" {
		return formatter.Print(link)
	}

	formatter.PrintSuccess(fmt.Sprintf("Created link: %s", link.ID))
	fmt.Printf("  Artifact:  %s (v%d)\n", link.ArtifactID, link.ArtifactVersion)
	fmt.Printf("  Document:  %s\n", link.DocumentID)
	if link.DocumentSection != "" {
		fmt.Printf("  Section:   %s\n", link.DocumentSection)
	}
	fmt.Printf("  Type:      %s\n", link.LinkType)

	return nil
}
