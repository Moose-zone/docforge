package workflow

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/docforge/research/src/llm"
	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/services/workflow"
	"github.com/docforge/research/src/storage"
	"github.com/spf13/cobra"
)

var (
	listCompleted bool
	listStage     string
)

func init() {
	listCmd.Flags().BoolVar(&listCompleted, "completed", false, "Show only completed sessions")
	listCmd.Flags().StringVar(&listStage, "stage", "", "Filter by workflow stage")
	prfaqCmd.AddCommand(listCmd)
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all PR/FAQ workflow sessions",
	Long: `List all PR/FAQ workflow sessions.

Example:
  # List all sessions
  docforge-research prfaq list

  # List only completed sessions
  docforge-research prfaq list --completed

  # Filter by stage
  docforge-research prfaq list --stage research_gather`,
	RunE: runList,
}

func runList(cmd *cobra.Command, args []string) error {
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

	// Build filters
	var completedPtr *bool
	var stagePtr *models.WorkflowStage

	if listCompleted {
		completedPtr = &listCompleted
	}

	if listStage != "" {
		stage := models.WorkflowStage(listStage)
		if !stage.IsValid() {
			return fmt.Errorf("invalid stage: %s", listStage)
		}
		stagePtr = &stage
	}

	// Get sessions
	ctx := context.Background()
	sessions, err := svc.ListSessions(ctx, completedPtr, stagePtr)
	if err != nil {
		return err
	}

	// Output
	outputFormat, _ := cmd.Flags().GetString("output")
	if outputFormat == "json" {
		data, err := json.MarshalIndent(sessions, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	}

	// Text output
	if len(sessions) == 0 {
		fmt.Println("No workflow sessions found.")
		return nil
	}

	fmt.Printf("Found %d session(s):\n\n", len(sessions))
	for _, session := range sessions {
		fmt.Printf("  %s\n", session.ID)
		fmt.Printf("    Stage: %s (%.0f%%)\n", session.Stage, session.Progress*100)
		fmt.Printf("    Created: %s\n", session.CreatedAt.Format("2006-01-02 15:04:05"))
		if session.DocumentID != "" {
			fmt.Printf("    Document: %s\n", session.DocumentID)
		}
		if session.Error != nil {
			fmt.Printf("    Error: %s\n", session.Error.Message)
		}
		fmt.Println()
	}

	return nil
}
