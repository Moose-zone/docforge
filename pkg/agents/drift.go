package agents

import (
	"context"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/services"
)

// DetectDrift scans for drift between artifacts and documents.
func (c *client) DetectDrift(ctx context.Context, opts *DriftOptions) ([]models.DriftRecord, error) {
	if opts == nil {
		opts = &DriftOptions{}
	}

	svc := services.NewDriftService(c.config.baseDir, nil)

	serviceOpts := &services.DetectDriftOptions{
		DocumentPath:        opts.DocumentPath,
		ArtifactID:          opts.ArtifactID,
		IncludeAcknowledged: opts.IncludeAcknowledged,
	}

	return svc.DetectDrift(ctx, serviceOpts)
}
