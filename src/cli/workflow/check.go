package workflow

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/docforge/research/src/llm"
	"github.com/docforge/research/src/services/citation"
	"github.com/docforge/research/src/services/workflow"
	"github.com/docforge/research/src/storage"
	"github.com/spf13/cobra"
)

func init() {
	prfaqCmd.AddCommand(checkCmd)
}

var checkCmd = &cobra.Command{
	Use:   "check <session-id>",
	Short: "Check if cited research has drifted since document generation",
	Long: `Check if any cited research artifacts have been updated since the document was generated.

This helps detect when the research backing your PR/FAQ document has changed and
may require document updates.

Example:
  docforge-research prfaq check wfs-a1b2c3d4

  # Output:
  # Session: wfs-a1b2c3d4
  # Document: prfaq-87654321
  # Status: UP TO DATE
  # All 5 cited artifacts unchanged since document generation.`,
	Args: cobra.ExactArgs(1),
	RunE: runCheck,
}

func runCheck(cmd *cobra.Command, args []string) error {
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

	// Get document
	ctx := context.Background()
	doc, err := svc.GetDocument(ctx, sessionID)
	if err != nil {
		return err
	}

	// Create citation generator and check drift
	citationGen := citation.NewGenerator(provider, artifactStore, nil, nil)
	result, err := citationGen.CheckDrift(ctx, doc)
	if err != nil {
		return fmt.Errorf("drift check failed: %w", err)
	}

	// Output
	outputFormat, _ := cmd.Flags().GetString("output")
	if outputFormat == "json" {
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	}

	// Text output
	fmt.Printf("Session: %s\n", result.SessionID)
	fmt.Printf("Document: %s\n", result.DocumentID)
	fmt.Printf("Status: %s\n", formatStatus(result.Status))

	if result.Status == "UP_TO_DATE" {
		fmt.Printf("All %d cited artifacts unchanged since document generation.\n", len(doc.Citations))
	} else {
		fmt.Printf("%d artifact(s) have been updated:\n", len(result.DriftedArtifacts))
		for _, drift := range result.DriftedArtifacts {
			fmt.Printf("  - %s: Updated %s (was cited at v%d, now v%d)\n",
				drift.ArtifactID,
				drift.UpdatedAt.Format("2006-01-02"),
				drift.CitedVersion,
				drift.CurrentVersion)
		}
		fmt.Println("\nRun 'prfaq regenerate' to update affected sections.")
	}

	return nil
}

// formatStatus formats the drift status for display.
func formatStatus(status string) string {
	if status == "UP_TO_DATE" {
		return "UP TO DATE"
	}
	return status
}
