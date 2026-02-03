package workflow

import (
	"context"
	"fmt"

	"github.com/docforge/research/src/llm"
	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/services/workflow"
	"github.com/docforge/research/src/storage"
	"github.com/spf13/cobra"
)

var regenerateSection string

func init() {
	regenerateCmd.Flags().StringVar(&regenerateSection, "section", "", "Section to regenerate (headline, subheadline, summary, problem, solution, customer_quote, call_to_action)")
	regenerateCmd.MarkFlagRequired("section")
	prfaqCmd.AddCommand(regenerateCmd)
}

var regenerateCmd = &cobra.Command{
	Use:   "regenerate <session-id>",
	Short: "Regenerate a specific section of a PR/FAQ document",
	Long: `Regenerate a specific section of a completed PR/FAQ document.

This allows you to update a single section without restarting the entire workflow.
The regenerated section will use the existing research artifacts.

Available sections:
  - headline
  - subheadline
  - summary
  - problem
  - solution
  - customer_quote
  - call_to_action

Example:
  docforge-research prfaq regenerate wfs-a1b2c3d4 --section solution`,
	Args: cobra.ExactArgs(1),
	RunE: runRegenerate,
}

func runRegenerate(cmd *cobra.Command, args []string) error {
	sessionID := args[0]

	// Validate section
	section := models.PRFAQSection(regenerateSection)
	if !section.IsValid() {
		return fmt.Errorf("invalid section: %s", regenerateSection)
	}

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

	// Regenerate section
	ctx := context.Background()
	fmt.Printf("Regenerating section: %s\n", section)

	if err := svc.RegenerateSection(ctx, sessionID, section); err != nil {
		return err
	}

	fmt.Printf("Section '%s' regenerated successfully.\n", section)
	fmt.Printf("Use 'prfaq get %s' to view the updated document.\n", sessionID)

	return nil
}
