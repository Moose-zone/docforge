package cli

import (
	"context"
	"os"

	"github.com/docforge/research/src/cli/workflow"
	"github.com/spf13/cobra"
)

var (
	// Global flags
	outputFormat string
	verbose      bool
	baseDir      string
)

// rootCmd represents the base command.
var rootCmd = &cobra.Command{
	Use:   "docforge-research",
	Short: "Research artifact management for DocForge",
	Long: `docforge-research is a CLI tool for managing research artifacts.

It provides commands to create, search, update, and manage research
artifacts with full provenance tracking, versioning, and lineage support.

Use this tool to:
  - Capture research from various sources (web, documents, interviews)
  - Search and filter artifacts by keywords, tags, and confidence
  - Track artifact versions and detect content drift
  - Link artifacts to documents with bidirectional lineage`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		// Initialize context with correlation ID
		// This will be set up in each command
	},
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.ExecuteContext(context.Background())
}

func init() {
	// Global flags available to all commands
	rootCmd.PersistentFlags().StringVarP(&outputFormat, "output", "o", "text", "Output format: text, json")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")
	rootCmd.PersistentFlags().StringVarP(&baseDir, "dir", "d", ".", "Base directory for .docforge storage")

	// Register PR/FAQ workflow commands
	rootCmd.AddCommand(workflow.GetPRFAQCmd())
}

// GetOutputFormat returns the current output format.
func GetOutputFormat() string {
	return outputFormat
}

// IsVerbose returns true if verbose mode is enabled.
func IsVerbose() bool {
	return verbose
}

// GetBaseDir returns the base directory for storage.
func GetBaseDir() string {
	return baseDir
}

// Main is the entry point for the CLI.
func Main() {
	if err := Execute(); err != nil {
		os.Exit(1)
	}
}
