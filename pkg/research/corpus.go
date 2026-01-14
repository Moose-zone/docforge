package research

import (
	"context"

	"github.com/docforge/research/src/services"
	"github.com/docforge/research/src/storage"
)

// CorpusInfo contains statistics about the research corpus.
type CorpusInfo = services.CorpusInfo

// GetCorpusInfo retrieves statistics about the research corpus.
func (c *Client) GetCorpusInfo(ctx context.Context) (*CorpusInfo, error) {
	artifactStore := storage.NewFileArtifactStore(c.paths)
	versionStore := storage.NewFileVersionStore(c.paths)
	linkStore := storage.NewFileLinkStore(c.paths)

	svc := services.NewCorpusService(
		artifactStore,
		versionStore,
		linkStore,
		c.paths.Root,
		c.logger.Logger,
	)

	return svc.GetInfo(ctx)
}
