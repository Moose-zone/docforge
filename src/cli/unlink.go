package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/docforge/research/pkg/research"
)

var unlinkCmd = &cobra.Command{
	Use:   "unlink <link-id>",
	Short: "Remove a link between an artifact and document",
	Long:  `Remove an existing link between a research artifact and a document.`,
	Example: `  # Remove a link
  docforge-research unlink lnk-a1b2c3d4`,
	Args: cobra.ExactArgs(1),
	RunE: runUnlink,
}

func init() {
	rootCmd.AddCommand(unlinkCmd)
}

func runUnlink(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	formatter := NewOutputFormatter(GetOutputFormat())
	linkID := args[0]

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

	// Remove link
	if err := client.UnlinkFromDocument(ctx, linkID); err != nil {
		return fmt.Errorf("failed to remove link: %w", err)
	}

	// Output result
	if GetOutputFormat() == "json" {
		return formatter.Print(map[string]string{
			"status":  "success",
			"link_id": linkID,
		})
	}

	formatter.PrintSuccess(fmt.Sprintf("Removed link: %s", linkID))
	return nil
}
