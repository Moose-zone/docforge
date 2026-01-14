package agents

import (
	"context"
	"fmt"
	"os"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/services"
)

// GetCoverageReport generates a coverage report for a document.
func (c *client) GetCoverageReport(ctx context.Context, documentPath string, opts *CoverageOptions) (*models.CoverageReport, error) {
	if opts == nil {
		opts = &CoverageOptions{}
	}

	// Check if file exists
	if _, err := os.Stat(documentPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("document not found: %s", documentPath)
	}

	svc := services.NewCoverageService(c.config.baseDir, nil)

	serviceOpts := &services.CoverageOptions{
		Threshold:        opts.Threshold,
		IncludeInherited: opts.IncludeInherited,
	}

	return svc.GetCoverage(ctx, documentPath, serviceOpts)
}
