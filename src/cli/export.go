package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/docforge/research/pkg/research"
)

var (
	exportOutput          string
	exportArtifacts       []string
	exportIncludeVersions bool
	exportIncludeLinks    bool
	exportProject         string
)

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export research artifacts",
	Long: `Export research artifacts to a JSON archive file.

The archive can include version history and document links.
Use this for backup, sharing, or migrating research between projects.`,
	Example: `  # Export all artifacts
  docforge-research export --output backup.json

  # Export specific artifacts
  docforge-research export --output partial.json --artifacts art-a1b2c3d4,art-e5f6g7h8

  # Export with version history and links
  docforge-research export --output full.json --include-versions --include-links

  # Export with project name
  docforge-research export --output backup.json --project "My Research Project"`,
	RunE: runExport,
}

func init() {
	rootCmd.AddCommand(exportCmd)

	exportCmd.Flags().StringVarP(&exportOutput, "output", "o", "", "Output file path (required)")
	exportCmd.Flags().StringSliceVar(&exportArtifacts, "artifacts", nil, "Specific artifact IDs to export (comma-separated)")
	exportCmd.Flags().BoolVar(&exportIncludeVersions, "include-versions", false, "Include version history")
	exportCmd.Flags().BoolVar(&exportIncludeLinks, "include-links", false, "Include document links")
	exportCmd.Flags().StringVar(&exportProject, "project", "", "Project name for metadata")

	exportCmd.MarkFlagRequired("output")
}

func runExport(cmd *cobra.Command, args []string) error {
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

	// Export
	input := research.ExportInput{
		ArtifactIDs:     exportArtifacts,
		IncludeVersions: exportIncludeVersions,
		IncludeLinks:    exportIncludeLinks,
		SourceProject:   exportProject,
	}

	if err := client.ExportToFile(ctx, input, exportOutput); err != nil {
		return fmt.Errorf("failed to export: %w", err)
	}

	// Get stats for output
	archive, _ := client.Export(ctx, input)

	// Output result
	if GetOutputFormat() == "json" {
		return formatter.Print(map[string]interface{}{
			"status":    "success",
			"file":      exportOutput,
			"artifacts": archive.Metadata.ArtifactCount,
			"versions":  archive.Metadata.VersionCount,
			"links":     archive.Metadata.LinkCount,
		})
	}

	formatter.PrintSuccess(fmt.Sprintf("Exported to %s", exportOutput))
	fmt.Printf("  Artifacts: %d\n", archive.Metadata.ArtifactCount)
	if exportIncludeVersions {
		fmt.Printf("  Versions:  %d\n", archive.Metadata.VersionCount)
	}
	if exportIncludeLinks {
		fmt.Printf("  Links:     %d\n", archive.Metadata.LinkCount)
	}

	return nil
}
