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

var artifactID string

func init() {
	artifactsCmd.Flags().StringVar(&artifactID, "id", "", "Specific artifact ID to view full content")
	prfaqCmd.AddCommand(artifactsCmd)
}

var artifactsCmd = &cobra.Command{
	Use:   "artifacts <session-id>",
	Short: "List research artifacts for a PR/FAQ workflow session",
	Long: `List all research artifacts generated for a workflow session.

Displays artifact IDs, titles, and quality scores.
Use --id to view the full content of a specific artifact.

Example:
  # List all artifacts for a session
  docforge-research prfaq artifacts wfs-a1b2c3d4

  # View full artifact content
  docforge-research prfaq artifacts wfs-a1b2c3d4 --id art-12345678`,
	Args: cobra.ExactArgs(1),
	RunE: runArtifacts,
}

func runArtifacts(cmd *cobra.Command, args []string) error {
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

	// Get artifacts
	ctx := context.Background()
	artifacts, err := svc.GetArtifacts(ctx, sessionID)
	if err != nil {
		return err
	}

	outputFormat, _ := cmd.Flags().GetString("output")

	// If specific artifact ID requested, show full content
	if artifactID != "" {
		return showArtifactDetails(artifacts, artifactID, outputFormat)
	}

	// List all artifacts
	return listArtifacts(artifacts, sessionID, outputFormat)
}

// showArtifactDetails displays full content of a specific artifact.
func showArtifactDetails(artifacts []*models.Artifact, id, format string) error {
	var target *models.Artifact
	for _, art := range artifacts {
		if art.ID == id {
			target = art
			break
		}
	}

	if target == nil {
		return fmt.Errorf("artifact not found: %s", id)
	}

	if format == "json" {
		data, err := json.MarshalIndent(target, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	}

	// Text output
	fmt.Printf("Artifact: %s\n", target.ID)
	fmt.Printf("Title: %s\n", target.Title)
	fmt.Printf("Source: %s\n", target.SourceRef.URL)
	fmt.Printf("Confidence: %s\n", target.Confidence)
	fmt.Printf("Retrieved: %s\n", target.RetrievalDate.Format("2006-01-02 15:04:05"))
	fmt.Printf("\nContent:\n%s\n", target.Content)

	return nil
}

// listArtifacts lists all artifacts with summary info.
func listArtifacts(artifacts []*models.Artifact, sessionID, format string) error {
	if format == "json" {
		// Create summary view
		summaries := make([]map[string]interface{}, len(artifacts))
		for i, art := range artifacts {
			summaries[i] = map[string]interface{}{
				"id":         art.ID,
				"title":      art.Title,
				"confidence": art.Confidence,
				"sourceUrl":  art.SourceRef.URL,
			}
		}
		data, err := json.MarshalIndent(map[string]interface{}{
			"sessionId": sessionID,
			"count":     len(artifacts),
			"artifacts": summaries,
		}, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	}

	// Text output
	if len(artifacts) == 0 {
		fmt.Printf("No artifacts found for session %s\n", sessionID)
		return nil
	}

	fmt.Printf("Session: %s\n", sessionID)
	fmt.Printf("Artifacts: %d\n\n", len(artifacts))

	for i, art := range artifacts {
		fmt.Printf("[%d] %s - %s\n", i+1, art.ID, art.Title)
		fmt.Printf("    Confidence: %s\n", art.Confidence)
		if art.SourceRef.URL != "" {
			fmt.Printf("    Source: %s\n", art.SourceRef.URL)
		}
		fmt.Println()
	}

	fmt.Printf("Use --id <artifact-id> to view full content\n")

	return nil
}
