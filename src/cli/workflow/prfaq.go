// Package workflow provides CLI commands for PR/FAQ workflow management.
package workflow

import (
	"github.com/spf13/cobra"
)

// prfaqCmd is the parent command for PR/FAQ workflow operations.
var prfaqCmd = &cobra.Command{
	Use:   "prfaq",
	Short: "PR/FAQ document generation workflow",
	Long: `Generate Amazon-style PR/FAQ documents from a writing prompt.

The prfaq command orchestrates a complete workflow that:
  - Analyzes your feature description
  - Identifies research topics
  - Generates research artifacts via web search
  - Scores research quality
  - Builds a complete PR/FAQ document
  - Creates a citations page

Examples:
  # Start a new PR/FAQ workflow
  docforge-research prfaq start "We're building an AI-powered code review tool..."

  # Check workflow status
  docforge-research prfaq status wfs-a1b2c3d4

  # Get the generated document
  docforge-research prfaq get wfs-a1b2c3d4

  # List all workflow sessions
  docforge-research prfaq list`,
}

// GetPRFAQCmd returns the prfaq command for registration.
func GetPRFAQCmd() *cobra.Command {
	return prfaqCmd
}
