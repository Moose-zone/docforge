package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/docforge/research/pkg/research"
	"github.com/docforge/research/src/services"
)

var (
	importFile            string
	importConflictPolicy  string
	importDryRun          bool
	importIncludeVersions bool
	importIncludeLinks    bool
)

var importCmd = &cobra.Command{
	Use:   "import",
	Short: "Import research artifacts",
	Long: `Import research artifacts from a JSON archive file.

Conflict policies:
  - skip: Skip artifacts that already exist
  - overwrite: Replace existing artifacts with imported data
  - rename: Import with new IDs, creating copies

Use --dry-run to preview changes without making them.`,
	Example: `  # Import with default policy (skip conflicts)
  docforge-research import --file backup.json

  # Preview import without making changes
  docforge-research import --file backup.json --dry-run

  # Import and overwrite existing artifacts
  docforge-research import --file backup.json --conflict overwrite

  # Import as copies with new IDs
  docforge-research import --file backup.json --conflict rename

  # Import with version history and links
  docforge-research import --file backup.json --include-versions --include-links`,
	RunE: runImport,
}

func init() {
	rootCmd.AddCommand(importCmd)

	importCmd.Flags().StringVarP(&importFile, "file", "f", "", "Input file path (required)")
	importCmd.Flags().StringVar(&importConflictPolicy, "conflict", "skip", "Conflict policy: skip, overwrite, rename")
	importCmd.Flags().BoolVar(&importDryRun, "dry-run", false, "Preview changes without making them")
	importCmd.Flags().BoolVar(&importIncludeVersions, "include-versions", false, "Import version history")
	importCmd.Flags().BoolVar(&importIncludeLinks, "include-links", false, "Import document links")

	importCmd.MarkFlagRequired("file")
}

func runImport(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	formatter := NewOutputFormatter(GetOutputFormat())

	// Validate conflict policy
	var policy services.ConflictPolicy
	switch importConflictPolicy {
	case "skip":
		policy = services.ConflictSkip
	case "overwrite":
		policy = services.ConflictOverwrite
	case "rename":
		policy = services.ConflictRename
	default:
		return fmt.Errorf("invalid conflict policy: %s (use: skip, overwrite, rename)", importConflictPolicy)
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

	// Import
	input := research.ImportInput{
		ConflictPolicy:  policy,
		DryRun:          importDryRun,
		IncludeVersions: importIncludeVersions,
		IncludeLinks:    importIncludeLinks,
	}

	result, err := client.ImportFromFile(ctx, importFile, input)
	if err != nil {
		return fmt.Errorf("failed to import: %w", err)
	}

	// Output result
	if GetOutputFormat() == "json" {
		return formatter.Print(result)
	}

	if importDryRun {
		formatter.PrintInfo("Dry run - no changes made")
	} else {
		formatter.PrintSuccess("Import complete")
	}

	fmt.Printf("  Imported:    %d\n", result.Imported)
	if result.Skipped > 0 {
		fmt.Printf("  Skipped:     %d\n", result.Skipped)
	}
	if result.Overwritten > 0 {
		fmt.Printf("  Overwritten: %d\n", result.Overwritten)
	}
	if result.Renamed > 0 {
		fmt.Printf("  Renamed:     %d\n", result.Renamed)
	}

	if len(result.IDMappings) > 0 {
		fmt.Println("\nID Mappings (old -> new):")
		for oldID, newID := range result.IDMappings {
			fmt.Printf("  %s -> %s\n", oldID, newID)
		}
	}

	if len(result.Errors) > 0 {
		fmt.Println("\nErrors:")
		for _, e := range result.Errors {
			fmt.Printf("  - %s\n", e)
		}
	}

	return nil
}
