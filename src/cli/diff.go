package cli

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/docforge/research/pkg/research"
)

var diffCmd = &cobra.Command{
	Use:   "diff <artifact-id> <from-version> <to-version>",
	Short: "Show differences between artifact versions",
	Long:  `Compare two versions of an artifact and display the differences.`,
	Example: `  # Compare version 1 and 2
  docforge-research diff art-a1b2c3d4 1 2`,
	Args: cobra.ExactArgs(3),
	RunE: runDiff,
}

func init() {
	rootCmd.AddCommand(diffCmd)
}

func runDiff(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	formatter := NewOutputFormatter(GetOutputFormat())

	artifactID := args[0]
	fromVersion, err := strconv.Atoi(args[1])
	if err != nil {
		return fmt.Errorf("invalid from version: %s", args[1])
	}
	toVersion, err := strconv.Atoi(args[2])
	if err != nil {
		return fmt.Errorf("invalid to version: %s", args[2])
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

	// Get diff
	diff, err := client.DiffVersions(ctx, artifactID, fromVersion, toVersion)
	if err != nil {
		return fmt.Errorf("failed to get diff: %w", err)
	}

	// Output result
	if GetOutputFormat() == "json" {
		return formatter.Print(diff)
	}

	fmt.Printf("Diff: %s (v%d -> v%d)\n\n", artifactID, fromVersion, toVersion)

	if diff.TitleChanged {
		fmt.Println("Title changed:")
		fmt.Printf("  - %s\n", diff.OldTitle)
		fmt.Printf("  + %s\n", diff.NewTitle)
		fmt.Println()
	}

	if len(diff.TagsRemoved) > 0 || len(diff.TagsAdded) > 0 {
		fmt.Println("Tags changed:")
		for _, tag := range diff.TagsRemoved {
			fmt.Printf("  - %s\n", tag)
		}
		for _, tag := range diff.TagsAdded {
			fmt.Printf("  + %s\n", tag)
		}
		fmt.Println()
	}

	if len(diff.ContentDiff) > 0 {
		fmt.Println("Content changes:")
		for _, line := range diff.ContentDiff {
			fmt.Printf("  %s\n", line)
		}
	}

	if !diff.TitleChanged && len(diff.TagsRemoved) == 0 && len(diff.TagsAdded) == 0 && len(diff.ContentDiff) == 0 {
		fmt.Println("No differences found.")
	}

	return nil
}
