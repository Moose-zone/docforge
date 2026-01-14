package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/docforge/research/pkg/research"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize the research library",
	Long: `Initialize the research library storage in the current directory.

This creates a .docforge directory with the necessary structure
for storing artifacts, links, and search indices.`,
	Example: `  # Initialize in current directory
  docforge-research init

  # Initialize in specific directory
  docforge-research init --dir /path/to/project`,
	RunE: runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	formatter := NewOutputFormatter(GetOutputFormat())

	// Create client
	client, err := research.NewClient(ctx, research.WithBaseDir(GetBaseDir()))
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}
	defer client.Close(ctx)

	// Check if already initialized
	if client.IsInitialized() {
		formatter.PrintInfo("Research library already initialized")
		return nil
	}

	// Initialize
	if err := client.Initialize(ctx); err != nil {
		return fmt.Errorf("failed to initialize: %w", err)
	}

	formatter.PrintSuccess(fmt.Sprintf("Initialized research library in %s/.docforge", GetBaseDir()))
	return nil
}
