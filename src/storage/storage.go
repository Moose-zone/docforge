package storage

import (
	"context"

	"github.com/docforge/research/src/models"
)

// ArtifactStore defines storage operations for artifacts.
type ArtifactStore interface {
	// Save persists an artifact to storage.
	Save(ctx context.Context, artifact *models.Artifact) error

	// Get retrieves an artifact by ID.
	Get(ctx context.Context, id string) (*models.Artifact, error)

	// Delete removes an artifact from storage.
	Delete(ctx context.Context, id string) error

	// List returns all artifact IDs in storage.
	List(ctx context.Context) ([]string, error)

	// Exists checks if an artifact exists.
	Exists(ctx context.Context, id string) (bool, error)
}

// VersionStore defines storage operations for artifact versions.
type VersionStore interface {
	// SaveVersion persists a version snapshot.
	SaveVersion(ctx context.Context, artifactID string, version *models.ArtifactVersion) error

	// GetVersion retrieves a specific version.
	GetVersion(ctx context.Context, artifactID string, versionNum int) (*models.ArtifactVersion, error)

	// ListVersions returns all version numbers for an artifact.
	ListVersions(ctx context.Context, artifactID string) ([]int, error)

	// GetLatestVersion returns the most recent version number.
	GetLatestVersion(ctx context.Context, artifactID string) (int, error)
}

// LinkStore defines storage operations for document links.
type LinkStore interface {
	// SaveLink persists a document link.
	SaveLink(ctx context.Context, link *models.DocumentLink) error

	// GetLink retrieves a link by ID.
	GetLink(ctx context.Context, id string) (*models.DocumentLink, error)

	// DeleteLink removes a link from storage.
	DeleteLink(ctx context.Context, id string) error

	// FindByArtifact returns all links for an artifact.
	FindByArtifact(ctx context.Context, artifactID string) ([]*models.DocumentLink, error)

	// FindByDocument returns all links for a document.
	FindByDocument(ctx context.Context, documentID string) ([]*models.DocumentLink, error)
}

// CorpusStore defines storage operations for research corpora.
type CorpusStore interface {
	// SaveCorpus persists a corpus.
	SaveCorpus(ctx context.Context, corpus *models.ResearchCorpus) error

	// GetCorpus retrieves a corpus by ID.
	GetCorpus(ctx context.Context, id string) (*models.ResearchCorpus, error)

	// DeleteCorpus removes a corpus from storage.
	DeleteCorpus(ctx context.Context, id string) error

	// ListCorpora returns all corpus IDs.
	ListCorpora(ctx context.Context) ([]string, error)
}

// Store combines all storage interfaces.
type Store interface {
	ArtifactStore
	VersionStore
	LinkStore
	CorpusStore

	// Initialize sets up the storage directory structure.
	Initialize(ctx context.Context) error

	// Close releases any resources held by the store.
	Close() error
}
