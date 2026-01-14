package research

import (
	"context"
	"fmt"
	"os"

	"github.com/docforge/research/src/search"
	"github.com/docforge/research/src/services"
	"github.com/docforge/research/src/storage"
)

// ImportInput contains input for importing.
type ImportInput struct {
	// ConflictPolicy defines how to handle conflicts: skip, overwrite, rename.
	ConflictPolicy services.ConflictPolicy

	// DryRun simulates the import without making changes.
	DryRun bool

	// IncludeVersions imports version history.
	IncludeVersions bool

	// IncludeLinks imports document links.
	IncludeLinks bool
}

// ImportOutput contains import results.
type ImportOutput = services.ImportResult

// Import imports an archive into the research library.
func (c *Client) Import(ctx context.Context, archive *services.ExportArchive, input ImportInput) (*ImportOutput, error) {
	artifactStore := storage.NewFileArtifactStore(c.paths)
	versionStore := storage.NewFileVersionStore(c.paths)
	linkStore := storage.NewFileLinkStore(c.paths)

	// Open search index for rebuilding
	var searchIndex *search.Index
	if !input.DryRun {
		var err error
		searchIndex, err = search.OpenIndex(c.paths.IndexPath())
		if err != nil {
			c.logger.WarnContext(ctx, "failed to open search index", "error", err)
		} else {
			defer searchIndex.Close()
		}
	}

	svc := services.NewImportService(artifactStore, versionStore, linkStore, searchIndex, c.logger.Logger)

	opts := services.ImportOptions{
		ConflictPolicy:  input.ConflictPolicy,
		DryRun:          input.DryRun,
		IncludeVersions: input.IncludeVersions,
		IncludeLinks:    input.IncludeLinks,
	}

	return svc.Import(ctx, archive, opts)
}

// ImportFromFile imports artifacts from a JSON file.
func (c *Client) ImportFromFile(ctx context.Context, filePath string, input ImportInput) (*ImportOutput, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read import file: %w", err)
	}

	archive, err := services.ParseExportArchive(data)
	if err != nil {
		return nil, err
	}

	return c.Import(ctx, archive, input)
}
