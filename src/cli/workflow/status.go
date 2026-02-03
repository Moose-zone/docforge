package workflow

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/docforge/research/src/llm"
	"github.com/docforge/research/src/services/workflow"
	"github.com/docforge/research/src/storage"
	"github.com/spf13/cobra"
)

func init() {
	prfaqCmd.AddCommand(statusCmd)
}

var statusCmd = &cobra.Command{
	Use:   "status <session-id>",
	Short: "Check the status of a PR/FAQ workflow",
	Long: `Check the status of a PR/FAQ workflow session.

Displays the current stage, progress percentage, and any errors.

Example:
  docforge-research prfaq status wfs-a1b2c3d4

  # Output:
  # Session: wfs-a1b2c3d4
  # Stage: research_gather (45%)
  # Progress: Gathering research from web sources`,
	Args: cobra.ExactArgs(1),
	RunE: runStatus,
}

func runStatus(cmd *cobra.Command, args []string) error {
	sessionID := args[0]

	// Get base directory
	baseDir, _ := cmd.Flags().GetString("dir")
	if baseDir == "" {
		baseDir = "."
	}

	// Initialize paths and stores
	paths := storage.NewPaths(baseDir)
	if !paths.Exists() {
		return fmt.Errorf("research library not initialized")
	}

	promptStore := storage.NewFilePromptStore(paths)
	sessionStore := storage.NewFileSessionStore(paths)
	documentStore := storage.NewFileDocumentStore(paths)
	artifactStore := storage.NewFileArtifactStore(paths)

	// Initialize LLM provider
	provider, err := llm.NewProviderFromEnv()
	if err != nil {
		return fmt.Errorf("failed to initialize LLM provider: %w", err)
	}
	defer provider.Close()

	// Create workflow service
	svc, err := workflow.NewService(&workflow.Config{
		PromptStore:   promptStore,
		SessionStore:  sessionStore,
		DocumentStore: documentStore,
		ArtifactStore: artifactStore,
		LLMProvider:   provider,
	})
	if err != nil {
		return fmt.Errorf("failed to create workflow service: %w", err)
	}

	// Get status
	ctx := context.Background()
	status, err := svc.GetStatus(ctx, sessionID)
	if err != nil {
		return err
	}

	// Output
	outputFormat, _ := cmd.Flags().GetString("output")
	if outputFormat == "json" {
		data, err := json.MarshalIndent(status, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	}

	// Text output
	fmt.Printf("Session: %s\n", status.SessionID)
	fmt.Printf("Stage: %s (%.0f%%)\n", status.Stage, status.Progress*100)
	fmt.Printf("Status: %s\n", status.StageDetail)
	if status.IsComplete {
		fmt.Println("Complete: Yes")
	} else {
		fmt.Println("Complete: No")
	}
	if status.Error != nil {
		fmt.Printf("Error: %s\n", status.Error.Message)
	}

	return nil
}
