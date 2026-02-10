// Package prfaq provides the SDK for the PR/FAQ workflow.
package prfaq

import (
	"context"
	"fmt"

	"github.com/docforge/research/src/llm"
	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/services/workflow"
	"github.com/docforge/research/src/storage"
)

// Client provides the SDK interface for PR/FAQ workflow operations.
type Client struct {
	svc *workflow.Service
}

// Status represents the current status of a workflow.
type Status = workflow.Status

// ProgressCallback is called during workflow execution to report progress.
type ProgressCallback = workflow.ProgressCallback

// ClientOptions configures the Client.
type ClientOptions struct {
	// BaseDir is the directory containing the .docforge storage.
	BaseDir string

	// LLMConfig is optional custom LLM configuration.
	// If nil, configuration is loaded from environment variables.
	LLMConfig *llm.Config
}

// NewClient creates a new PR/FAQ workflow client.
// The baseDir should be the directory containing the .docforge folder.
func NewClient(baseDir string) (*Client, error) {
	return NewClientWithOptions(&ClientOptions{
		BaseDir: baseDir,
	})
}

// NewClientWithOptions creates a new client with custom options.
func NewClientWithOptions(opts *ClientOptions) (*Client, error) {
	if opts == nil {
		opts = &ClientOptions{BaseDir: "."}
	}
	if opts.BaseDir == "" {
		opts.BaseDir = "."
	}

	// Initialize paths
	paths := storage.NewPaths(opts.BaseDir)
	if !paths.Exists() {
		return nil, fmt.Errorf("research library not initialized at %s. Run 'docforge-research init' first", opts.BaseDir)
	}

	// Initialize stores
	promptStore := storage.NewFilePromptStore(paths)
	sessionStore := storage.NewFileSessionStore(paths)
	documentStore := storage.NewFileDocumentStore(paths)
	artifactStore := storage.NewFileArtifactStore(paths)

	// Initialize LLM provider
	var provider llm.Provider
	var err error

	if opts.LLMConfig != nil {
		provider, err = llm.NewProvider(opts.LLMConfig)
	} else {
		provider, err = llm.NewProviderFromEnv()
	}
	if err != nil {
		return nil, fmt.Errorf("failed to initialize LLM provider: %w", err)
	}

	// Create workflow service
	svc, err := workflow.NewService(&workflow.Config{
		PromptStore:   promptStore,
		SessionStore:  sessionStore,
		DocumentStore: documentStore,
		ArtifactStore: artifactStore,
		LLMProvider:   provider,
	})
	if err != nil {
		provider.Close()
		return nil, fmt.Errorf("failed to create workflow service: %w", err)
	}

	return &Client{svc: svc}, nil
}

// Start initiates a new PR/FAQ workflow from a writing prompt.
// The callback is optional and will be called with progress updates.
func (c *Client) Start(ctx context.Context, prompt string, callback ProgressCallback) (string, error) {
	if callback != nil {
		c.svc.SetProgressCallback(callback)
	}
	return c.svc.Start(ctx, prompt)
}

// GetStatus returns the current status of a workflow session.
func (c *Client) GetStatus(ctx context.Context, sessionID string) (*Status, error) {
	return c.svc.GetStatus(ctx, sessionID)
}

// GetDocument returns the generated PR/FAQ document.
// Returns an error if the workflow is not complete.
func (c *Client) GetDocument(ctx context.Context, sessionID string) (*models.PRFAQDocument, error) {
	return c.svc.GetDocument(ctx, sessionID)
}

// WaitForDocument polls until the workflow completes and returns the document.
func (c *Client) WaitForDocument(ctx context.Context, sessionID string) (*models.PRFAQDocument, error) {
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
			status, err := c.svc.GetStatus(ctx, sessionID)
			if err != nil {
				return nil, err
			}

			if status.IsComplete {
				if status.Error != nil {
					return nil, fmt.Errorf("workflow failed: %s", status.Error.Message)
				}
				return c.svc.GetDocument(ctx, sessionID)
			}

			// Wait before polling again (handled by context timeout)
		}
	}
}

// Cancel stops an in-progress workflow.
func (c *Client) Cancel(ctx context.Context, sessionID string) error {
	return c.svc.Cancel(ctx, sessionID)
}

// ListSessions returns all workflow sessions.
func (c *Client) ListSessions(ctx context.Context) ([]*models.WorkflowSession, error) {
	return c.svc.ListSessions(ctx, nil, nil)
}

// GetArtifacts returns the research artifacts generated for a workflow session.
func (c *Client) GetArtifacts(ctx context.Context, sessionID string) ([]*models.Artifact, error) {
	return c.svc.GetArtifacts(ctx, sessionID)
}

// ResearchStats provides statistics about research generation.
type ResearchStats = workflow.ResearchStats

// RegenerateSection regenerates a specific section of the document.
func (c *Client) RegenerateSection(ctx context.Context, sessionID string, section models.PRFAQSection) error {
	return c.svc.RegenerateSection(ctx, sessionID, section)
}

// PRFAQSection type alias for SDK users.
type PRFAQSection = models.PRFAQSection

// Section constants for SDK users.
const (
	SectionHeadline    = models.PRFAQSectionHeadline
	SectionSubheadline = models.PRFAQSectionSubheadline
	SectionSummary     = models.PRFAQSectionSummary
	SectionProblem     = models.PRFAQSectionProblem
	SectionSolution    = models.PRFAQSectionSolution
	SectionQuote       = models.PRFAQSectionQuote
	SectionCTA         = models.PRFAQSectionCTA
)
