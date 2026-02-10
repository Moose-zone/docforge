// Package contracts defines the service interfaces for the PR/FAQ workflow.
// This file contains the document building contracts.
package contracts

import (
	"context"

	"github.com/docforge/research/src/models"
)

// DocumentBuilder constructs the PR/FAQ document from research artifacts.
type DocumentBuilder interface {
	// Build creates the complete PR/FAQ document from analysis and research.
	// Fulfills FR-005, FR-006 (generate PR/FAQ with all sections).
	Build(ctx context.Context, input *BuildInput) (*models.PRFAQDocument, error)

	// BuildSection generates or regenerates a single section.
	// Used for FR-014 (section regeneration).
	BuildSection(ctx context.Context, docID string, section models.PRFAQSection, artifacts []*models.Artifact) (*models.SectionContent, error)
}

// BuildInput contains all data needed to build the PR/FAQ document.
type BuildInput struct {
	// SessionID is the workflow session reference.
	SessionID string

	// Analysis is the prompt analysis result.
	Analysis *AnalysisResult

	// Artifacts are all research artifacts available for citation.
	Artifacts []*models.Artifact

	// QualityScores maps artifact IDs to their quality scores (from 003).
	QualityScores map[string]float64
}

// BuildResult contains the generated document with metadata.
type BuildResult struct {
	Document *models.PRFAQDocument

	// UnverifiedClaims lists claims without research support (FR-015).
	UnverifiedClaims []models.Claim

	// Stats provides generation statistics.
	Stats BuildStats
}

// BuildStats summarizes the document build process.
type BuildStats struct {
	SectionsGenerated  int
	FAQsGenerated      int
	ClaimsIdentified   int
	ClaimsVerified     int
	ClaimsUnverified   int
	ArtifactsCited     int
}

// FAQGenerator creates FAQ entries from research and document context.
type FAQGenerator interface {
	// Generate creates FAQ entries based on the document content.
	// Fulfills FR-013 (at least 3 FAQ entries).
	Generate(ctx context.Context, document *models.PRFAQDocument, artifacts []*models.Artifact) ([]models.FAQEntry, error)
}
