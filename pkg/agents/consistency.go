package agents

import (
	"context"
	"fmt"
	"os"

	"github.com/docforge/research/src/llm"
	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/services"
)

// CheckConsistency checks document consistency against linked research.
func (c *client) CheckConsistency(ctx context.Context, documentPath string, opts *ConsistencyOptions) (*models.ConsistencyReport, error) {
	if opts == nil {
		opts = &ConsistencyOptions{}
	}

	// Check if file exists
	if _, err := os.Stat(documentPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("document not found: %s", documentPath)
	}

	// Create consistency service
	svc, err := services.NewConsistencyService(c.config.baseDir, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create consistency service: %w", err)
	}

	// Configure LLM provider if specified
	if opts.LLMProvider != "" || c.config.llmProvider != "" {
		provider := opts.LLMProvider
		if provider == "" {
			provider = c.config.llmProvider
		}

		model := opts.Model
		if model == "" {
			model = c.config.llmModel
		}

		llmConfig := llm.LoadFromEnv()
		llmConfig.Provider = provider
		if model != "" {
			llmConfig.Model = model
		}

		llmProvider, err := llm.NewProvider(llmConfig)
		if err != nil {
			return nil, fmt.Errorf("failed to create LLM provider: %w", err)
		}
		defer llmProvider.Close()

		svc.WithLLMProvider(llmProvider)
	}

	// Run consistency check
	serviceOpts := &services.ConsistencyCheckOptions{
		Sections:    opts.Sections,
		LLMProvider: opts.LLMProvider,
		Model:       opts.Model,
	}

	return svc.Check(ctx, documentPath, serviceOpts)
}
