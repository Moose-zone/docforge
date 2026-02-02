package workflow

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/docforge/research/src/llm"
	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/services/workflow"
	"github.com/docforge/research/src/storage"
	"github.com/spf13/cobra"
)

var (
	startTimeout      int
	startTargetAudience string
)

func init() {
	startCmd.Flags().IntVar(&startTimeout, "timeout", 600, "Workflow timeout in seconds (max 600)")
	startCmd.Flags().StringVar(&startTargetAudience, "audience", "", "Target audience (e.g., 'executives', 'engineering team')")
	prfaqCmd.AddCommand(startCmd)
}

var startCmd = &cobra.Command{
	Use:   "start <prompt>",
	Short: "Start a new PR/FAQ generation workflow",
	Long: `Start a new PR/FAQ generation workflow from a writing prompt.

The prompt should describe your product or feature in detail (minimum 50 characters).
Include information about:
  - What problem it solves
  - Key features and capabilities
  - Target users or customers
  - Any relevant technical details

Example:
  docforge-research prfaq start "We're building an AI-powered code review tool that
  automatically identifies bugs, security vulnerabilities, and style issues. It
  integrates with GitHub and GitLab, runs on every pull request, and provides
  inline suggestions with explanations."`,
	Args: cobra.ExactArgs(1),
	RunE: runStart,
}

func runStart(cmd *cobra.Command, args []string) error {
	promptText := args[0]

	// Validate prompt length
	if len(promptText) < models.MinPromptLength {
		return fmt.Errorf("prompt must be at least %d characters (got %d)", models.MinPromptLength, len(promptText))
	}

	// Get base directory from parent command
	baseDir, _ := cmd.Flags().GetString("dir")
	if baseDir == "" {
		baseDir = "."
	}

	// Initialize paths and stores
	paths := storage.NewPaths(baseDir)
	if !paths.Exists() {
		return fmt.Errorf("research library not initialized. Run 'docforge-research init' first")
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

	// Set up progress callback for CLI output
	outputFormat, _ := cmd.Flags().GetString("output")
	if outputFormat != "json" {
		svc.SetProgressCallback(func(status *workflow.Status) {
			fmt.Fprintf(os.Stderr, "Stage: %s (%.0f%%)\n", status.Stage, status.Progress*100)
			if status.StageDetail != "" {
				fmt.Fprintf(os.Stderr, "  %s\n", status.StageDetail)
			}
		})
	}

	// Create context with timeout
	timeout := time.Duration(startTimeout) * time.Second
	if timeout > 10*time.Minute {
		timeout = 10 * time.Minute // SC-001: max 10 minutes
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// Start workflow
	fmt.Fprintf(os.Stderr, "Starting PR/FAQ workflow...\n")
	sessionID, err := svc.Start(ctx, promptText)
	if err != nil {
		return fmt.Errorf("workflow failed: %w", err)
	}

	// Output result
	if outputFormat == "json" {
		fmt.Printf(`{"sessionId": "%s", "status": "started"}%s`, sessionID, "\n")
	} else {
		fmt.Printf("\nWorkflow complete!\n")
		fmt.Printf("Session ID: %s\n", sessionID)
		fmt.Printf("\nTo view the document:\n")
		fmt.Printf("  docforge-research prfaq get %s\n", sessionID)
	}

	return nil
}
