package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/docforge/research/src/llm"
	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/services/workflow"
	"github.com/docforge/research/src/storage"
	"github.com/spf13/cobra"
)

func init() {
	prfaqCmd.AddCommand(getCmd)
}

var getCmd = &cobra.Command{
	Use:   "get <session-id>",
	Short: "Get the generated PR/FAQ document",
	Long: `Get the generated PR/FAQ document for a workflow session.

The document is output as Markdown by default, suitable for saving to a file.
Use --output json for structured output.

Example:
  # Display document
  docforge-research prfaq get wfs-a1b2c3d4

  # Save to file
  docforge-research prfaq get wfs-a1b2c3d4 > prfaq-document.md

  # Get as JSON
  docforge-research prfaq get wfs-a1b2c3d4 --output json`,
	Args: cobra.ExactArgs(1),
	RunE: runGet,
}

func runGet(cmd *cobra.Command, args []string) error {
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

	// Initialize LLM provider (needed for service, even if not used here)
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

	// Output
	outputFormat, _ := cmd.Flags().GetString("output")
	if outputFormat == "json" {
		return outputDocumentJSON(doc)
	}

	return outputDocumentMarkdown(doc)
}

// outputDocumentJSON outputs the document as JSON.
func outputDocumentJSON(doc *models.PRFAQDocument) error {
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

// outputDocumentMarkdown outputs the document as Markdown.
func outputDocumentMarkdown(doc *models.PRFAQDocument) error {
	var sb strings.Builder

	// Title
	sb.WriteString("# ")
	sb.WriteString(doc.Title)
	sb.WriteString("\n\n")

	// Press Release section
	sb.WriteString("## Press Release\n\n")
	sb.WriteString("**FOR IMMEDIATE RELEASE**\n\n")

	// Headline
	if content := doc.GetSection(models.PRFAQSectionHeadline); content != nil {
		sb.WriteString("### ")
		sb.WriteString(content.Content)
		sb.WriteString("\n\n")
	}

	// Subheadline
	if content := doc.GetSection(models.PRFAQSectionSubheadline); content != nil {
		sb.WriteString("*")
		sb.WriteString(content.Content)
		sb.WriteString("*\n\n")
	}

	// Summary
	if content := doc.GetSection(models.PRFAQSectionSummary); content != nil {
		sb.WriteString(content.Content)
		sb.WriteString("\n\n")
	}

	// Problem
	if content := doc.GetSection(models.PRFAQSectionProblem); content != nil {
		sb.WriteString("### The Problem\n\n")
		sb.WriteString(content.Content)
		sb.WriteString("\n\n")
	}

	// Solution
	if content := doc.GetSection(models.PRFAQSectionSolution); content != nil {
		sb.WriteString("### The Solution\n\n")
		sb.WriteString(content.Content)
		sb.WriteString("\n\n")
	}

	// Customer Quote
	if content := doc.GetSection(models.PRFAQSectionQuote); content != nil {
		sb.WriteString("> ")
		sb.WriteString(content.Content)
		sb.WriteString("\n\n")
	}

	// Call to Action
	if content := doc.GetSection(models.PRFAQSectionCTA); content != nil {
		sb.WriteString("### Get Started\n\n")
		sb.WriteString(content.Content)
		sb.WriteString("\n\n")
	}

	// Horizontal rule before FAQs
	sb.WriteString("---\n\n")

	// FAQs
	sb.WriteString("## Frequently Asked Questions\n\n")

	// Customer FAQs
	hasCustomerFAQs := false
	for _, faq := range doc.FAQEntries {
		if faq.Category == "customer" {
			if !hasCustomerFAQs {
				sb.WriteString("### Customer FAQs\n\n")
				hasCustomerFAQs = true
			}
			sb.WriteString("**Q: ")
			sb.WriteString(faq.Question)
			sb.WriteString("**\n\n")
			sb.WriteString("A: ")
			sb.WriteString(faq.Answer)
			sb.WriteString("\n\n")
		}
	}

	// Internal FAQs
	hasInternalFAQs := false
	for _, faq := range doc.FAQEntries {
		if faq.Category == "internal" {
			if !hasInternalFAQs {
				sb.WriteString("### Internal FAQs\n\n")
				hasInternalFAQs = true
			}
			sb.WriteString("**Q: ")
			sb.WriteString(faq.Question)
			sb.WriteString("**\n\n")
			sb.WriteString("A: ")
			sb.WriteString(faq.Answer)
			sb.WriteString("\n\n")
		}
	}

	// Citations (if any)
	if len(doc.Citations) > 0 {
		sb.WriteString("---\n\n")
		sb.WriteString("## Citations\n\n")
		for _, cite := range doc.Citations {
			sb.WriteString(fmt.Sprintf("[%d] %s", cite.Order, cite.ArtifactTitle))
			if cite.QualityScore != nil {
				sb.WriteString(fmt.Sprintf(" (Score: %.2f)", *cite.QualityScore))
			}
			if cite.SourceURL != "" {
				sb.WriteString(fmt.Sprintf(" - %s", cite.SourceURL))
			}
			sb.WriteString("\n")
		}
	}

	fmt.Print(sb.String())
	return nil
}
