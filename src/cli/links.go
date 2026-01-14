package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/docforge/research/pkg/research"
	"github.com/docforge/research/src/models"
)

var (
	linksArtifactID string
	linksDocumentID string
)

var linksCmd = &cobra.Command{
	Use:   "links",
	Short: "Show links for an artifact or document",
	Long: `Display all links for a research artifact or document.

Use --artifact to show all documents linked to an artifact.
Use --document to show all artifacts linked to a document.`,
	Example: `  # Show links for an artifact
  docforge-research links --artifact art-a1b2c3d4

  # Show links for a document
  docforge-research links --document doc-123`,
	RunE: runLinks,
}

func init() {
	rootCmd.AddCommand(linksCmd)

	linksCmd.Flags().StringVar(&linksArtifactID, "artifact", "", "Show links for this artifact")
	linksCmd.Flags().StringVar(&linksDocumentID, "document", "", "Show links for this document")
}

func runLinks(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	formatter := NewOutputFormatter(GetOutputFormat())

	if linksArtifactID == "" && linksDocumentID == "" {
		return fmt.Errorf("specify --artifact or --document")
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

	// Get links
	if linksArtifactID != "" {
		links, err := client.GetArtifactLinks(ctx, linksArtifactID)
		if err != nil {
			return fmt.Errorf("failed to get links: %w", err)
		}

		if GetOutputFormat() == "json" {
			return formatter.Print(links)
		}

		if len(links) == 0 {
			fmt.Printf("No links found for artifact %s\n", linksArtifactID)
			return nil
		}

		fmt.Printf("Links for artifact %s (%d link(s)):\n\n", linksArtifactID, len(links))
		for _, link := range links {
			printLink(link)
		}
		return nil
	}

	if linksDocumentID != "" {
		links, err := client.GetDocumentLinks(ctx, linksDocumentID)
		if err != nil {
			return fmt.Errorf("failed to get links: %w", err)
		}

		if GetOutputFormat() == "json" {
			return formatter.Print(links)
		}

		if len(links) == 0 {
			fmt.Printf("No links found for document %s\n", linksDocumentID)
			return nil
		}

		fmt.Printf("Links for document %s (%d link(s)):\n\n", linksDocumentID, len(links))
		for _, link := range links {
			printLink(link)
		}
		return nil
	}

	return nil
}

func printLink(link *models.DocumentLink) {
	fmt.Printf("Link: %s\n", link.ID)
	fmt.Printf("  Artifact:  %s (v%d)\n", link.ArtifactID, link.ArtifactVersion)
	fmt.Printf("  Document:  %s\n", link.DocumentID)
	if link.DocumentSection != "" {
		fmt.Printf("  Section:   %s\n", link.DocumentSection)
	}
	fmt.Printf("  Type:      %s\n", link.LinkType)
	fmt.Printf("  Linked:    %s\n", link.LinkedAt.Format("2006-01-02 15:04:05"))

	if link.HasDrift {
		fmt.Printf("  ⚠️  DRIFT DETECTED (artifact updated since linking)\n")
	}
	if link.SourceDeleted {
		fmt.Printf("  ⚠️  SOURCE DELETED (artifact has been deleted)\n")
	}
	if link.Notes != "" {
		fmt.Printf("  Notes:     %s\n", link.Notes)
	}
	fmt.Println()
}
