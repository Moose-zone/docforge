package research

import (
	"context"
	"fmt"
	"os"

	"github.com/docforge/research/src/services"
	"github.com/docforge/research/src/storage"
)

// ExportInput contains input for exporting.
type ExportInput struct {
	// ArtifactIDs specifies which artifacts to export. If empty, exports all.
	ArtifactIDs []string

	// IncludeVersions includes version history in the export.
	IncludeVersions bool

	// IncludeLinks includes document links in the export.
	IncludeLinks bool

	// SourceProject is an optional project name for metadata.
	SourceProject string
}

// ExportOutput is the exported archive.
type ExportOutput = services.ExportArchive

// Export exports artifacts to an archive.
func (c *Client) Export(ctx context.Context, input ExportInput) (*ExportOutput, error) {
	artifactStore := storage.NewFileArtifactStore(c.paths)
	versionStore := storage.NewFileVersionStore(c.paths)
	linkStore := storage.NewFileLinkStore(c.paths)

	svc := services.NewExportService(artifactStore, versionStore, linkStore, c.logger.Logger)

	opts := services.ExportOptions{
		ArtifactIDs:     input.ArtifactIDs,
		IncludeVersions: input.IncludeVersions,
		IncludeLinks:    input.IncludeLinks,
		SourceProject:   input.SourceProject,
	}

	return svc.Export(ctx, opts)
}

// ExportToFile exports artifacts to a JSON file.
func (c *Client) ExportToFile(ctx context.Context, input ExportInput, filePath string) error {
	archive, err := c.Export(ctx, input)
	if err != nil {
		return err
	}

	data, err := archive.ToJSON()
	if err != nil {
		return fmt.Errorf("failed to serialize archive: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write export file: %w", err)
	}

	return nil
}
