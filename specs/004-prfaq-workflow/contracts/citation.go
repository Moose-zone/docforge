// Package contracts defines the service interfaces for the PR/FAQ workflow.
// This file contains the citation generation contracts.
package contracts

import (
	"context"

	"github.com/docforge/research/src/models"
)

// CitationGenerator creates the citations page for a PR/FAQ document.
type CitationGenerator interface {
	// Generate creates citations linking document claims to research artifacts.
	// Fulfills FR-007, FR-008 (link claims to artifacts, generate citations page).
	Generate(ctx context.Context, document *models.PRFAQDocument, artifacts []*models.Artifact, scores map[string]float64) ([]models.Citation, error)

	// FormatCitationsPage renders the citations as markdown.
	FormatCitationsPage(citations []models.Citation) string
}

// CitationResult contains the generated citations with metadata.
type CitationResult struct {
	Citations []models.Citation

	// OrphanedArtifacts are artifacts that weren't cited in the document.
	OrphanedArtifacts []string

	// Stats provides citation statistics.
	Stats CitationStats
}

// CitationStats summarizes the citation generation.
type CitationStats struct {
	TotalCitations     int
	ArtifactsCited     int
	SectionsCovered    int
	HighQualityCites   int // Score >= 0.7
	LowQualityCites    int // Score < 0.5
}

// ClaimExtractor identifies claims in document content.
type ClaimExtractor interface {
	// Extract identifies factual claims from section content.
	// Each claim can then be linked to supporting research.
	Extract(ctx context.Context, content string, section models.PRFAQSection) ([]models.Claim, error)
}

// ClaimMatcher links claims to supporting research artifacts.
type ClaimMatcher interface {
	// Match finds research artifacts that support a claim.
	// Returns artifact IDs and verification status.
	Match(ctx context.Context, claim models.Claim, artifacts []*models.Artifact) (*MatchResult, error)
}

// MatchResult contains the matching result for a claim.
type MatchResult struct {
	ClaimID        string
	ArtifactIDs    []string
	Verification   models.ClaimVerification
	Confidence     float64
	MatchRationale string
}
