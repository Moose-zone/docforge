package research

import (
	"context"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/services"
	"github.com/docforge/research/src/storage"
)

// UpdateArtifactInput contains input for updating an artifact.
type UpdateArtifactInput struct {
	// Title is the new title (optional).
	Title *string

	// Content is the new content (optional).
	Content *string

	// Confidence is the new confidence level (optional).
	Confidence *models.ConfidenceLevel

	// Tags are the new tags (optional, replaces existing).
	Tags []string

	// ChangeReason describes why the change was made.
	ChangeReason string
}

// UpdateArtifact updates an artifact and creates a version snapshot.
func (c *Client) UpdateArtifact(ctx context.Context, id string, input UpdateArtifactInput) (*models.Artifact, error) {
	artifactStore := storage.NewFileArtifactStore(c.paths)
	versionStore := storage.NewFileVersionStore(c.paths)
	svc := services.NewArtifactService(artifactStore, c.logger.Logger)

	opts := services.UpdateOptions{
		Title:        input.Title,
		Content:      input.Content,
		Confidence:   input.Confidence,
		Tags:         input.Tags,
		ChangeReason: input.ChangeReason,
	}

	artifact, err := svc.Update(ctx, id, opts, versionStore)
	if err != nil {
		return nil, err
	}

	// Reindex the artifact
	if err := c.indexArtifact(ctx, artifact); err != nil {
		c.logger.WarnContext(ctx, "failed to reindex artifact", "id", artifact.ID, "error", err)
	}

	return artifact, nil
}

// DeleteArtifact soft-deletes an artifact.
func (c *Client) DeleteArtifact(ctx context.Context, id string) (*models.Artifact, error) {
	artifactStore := storage.NewFileArtifactStore(c.paths)
	svc := services.NewArtifactService(artifactStore, c.logger.Logger)

	artifact, err := svc.Delete(ctx, id)
	if err != nil {
		return nil, err
	}

	// Reindex to mark as deleted
	if err := c.indexArtifact(ctx, artifact); err != nil {
		c.logger.WarnContext(ctx, "failed to reindex deleted artifact", "id", artifact.ID, "error", err)
	}

	return artifact, nil
}

// GetVersionHistory returns all versions of an artifact.
func (c *Client) GetVersionHistory(ctx context.Context, artifactID string) ([]*models.ArtifactVersion, error) {
	artifactStore := storage.NewFileArtifactStore(c.paths)
	versionStore := storage.NewFileVersionStore(c.paths)
	svc := services.NewVersionService(versionStore, artifactStore, c.logger.Logger)

	return svc.GetHistory(ctx, artifactID)
}

// GetVersion returns a specific version of an artifact.
func (c *Client) GetVersion(ctx context.Context, artifactID string, version int) (*models.ArtifactVersion, error) {
	artifactStore := storage.NewFileArtifactStore(c.paths)
	versionStore := storage.NewFileVersionStore(c.paths)
	svc := services.NewVersionService(versionStore, artifactStore, c.logger.Logger)

	return svc.GetVersion(ctx, artifactID, version)
}

// DiffVersionsOutput contains the differences between two versions.
type DiffVersionsOutput = services.DiffResult

// DiffVersions compares two versions and returns the differences.
func (c *Client) DiffVersions(ctx context.Context, artifactID string, fromVersion, toVersion int) (*DiffVersionsOutput, error) {
	artifactStore := storage.NewFileArtifactStore(c.paths)
	versionStore := storage.NewFileVersionStore(c.paths)
	svc := services.NewVersionService(versionStore, artifactStore, c.logger.Logger)

	return svc.Diff(ctx, artifactID, fromVersion, toVersion)
}
