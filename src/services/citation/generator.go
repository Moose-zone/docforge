// Package citation provides citation generation services for PR/FAQ documents.
package citation

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/docforge/research/src/llm"
	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/services"
	"github.com/docforge/research/src/storage"
)

// Generator generates citations for PR/FAQ documents.
type Generator struct {
	provider      llm.Provider
	artifactStore storage.ArtifactStore
	linkStore     storage.LinkStore
	qualityStore  storage.QualityScoreStore
	driftSvc      *services.DriftService
}

// NewGenerator creates a new citation generator.
func NewGenerator(
	provider llm.Provider,
	artifactStore storage.ArtifactStore,
	linkStore storage.LinkStore,
	qualityStore storage.QualityScoreStore,
) *Generator {
	return &Generator{
		provider:      provider,
		artifactStore: artifactStore,
		linkStore:     linkStore,
		qualityStore:  qualityStore,
	}
}

// WithDriftService sets the drift service for drift detection.
func (g *Generator) WithDriftService(driftSvc *services.DriftService) *Generator {
	g.driftSvc = driftSvc
	return g
}

// GenerateRequest contains inputs for citation generation.
type GenerateRequest struct {
	Document      *models.PRFAQDocument
	Artifacts     []*models.Artifact
	QualityScores map[string]*models.QualityScore
}

// Generate creates citations linking document claims to research artifacts.
func (g *Generator) Generate(ctx context.Context, req *GenerateRequest) ([]models.Citation, error) {
	if req == nil || req.Document == nil {
		return nil, fmt.Errorf("invalid generate request")
	}

	var citations []models.Citation
	citationOrder := 1

	// Create citations for each artifact
	for _, art := range req.Artifacts {
		citation, err := models.NewCitation(art.ID, art.Title, citationOrder)
		if err != nil {
			continue
		}

		// Set source URL
		citation.SetSourceURL(art.SourceRef.URL)

		// Add quality score if available
		if req.QualityScores != nil {
			if score, ok := req.QualityScores[art.ID]; ok {
				citation.SetQualityScore(score.Value)
			}
		}

		// Match claims to artifacts using semantic similarity
		matchedSections, matchedClaims := g.matchClaimsToArtifact(req.Document, art)
		for _, section := range matchedSections {
			citation.AddSection(section)
		}
		for _, claimID := range matchedClaims {
			citation.AddClaim(claimID)
		}

		citations = append(citations, *citation)
		citationOrder++
	}

	return citations, nil
}

// matchClaimsToArtifact finds claims that match the artifact content.
func (g *Generator) matchClaimsToArtifact(doc *models.PRFAQDocument, artifact *models.Artifact) ([]models.PRFAQSection, []string) {
	var sections []models.PRFAQSection
	var claimIDs []string

	// Simple keyword matching for now
	artContent := strings.ToLower(artifact.Content)
	artTitle := strings.ToLower(artifact.Title)

	for section, content := range doc.Sections {
		for _, claim := range content.Claims {
			// Check if claim text has overlap with artifact
			claimWords := strings.Fields(strings.ToLower(claim.Text))
			matchCount := 0
			for _, word := range claimWords {
				if len(word) > 3 && (strings.Contains(artContent, word) || strings.Contains(artTitle, word)) {
					matchCount++
				}
			}

			// If significant overlap, consider it a match
			if len(claimWords) > 0 && float64(matchCount)/float64(len(claimWords)) > 0.3 {
				if !containsSection(sections, section) {
					sections = append(sections, section)
				}
				claimIDs = append(claimIDs, claim.ID)
			}
		}
	}

	return sections, claimIDs
}

// containsSection checks if a section is in the slice.
func containsSection(sections []models.PRFAQSection, section models.PRFAQSection) bool {
	for _, s := range sections {
		if s == section {
			return true
		}
	}
	return false
}

// FormatCitationsPage formats citations as markdown.
func (g *Generator) FormatCitationsPage(citations []models.Citation) string {
	var sb strings.Builder

	sb.WriteString("## Citations\n\n")

	for _, cite := range citations {
		sb.WriteString(fmt.Sprintf("[%d] %s", cite.Order, cite.ArtifactTitle))
		if cite.QualityScore != nil {
			sb.WriteString(fmt.Sprintf(" (Score: %.2f)", *cite.QualityScore))
		}
		if cite.SourceURL != "" {
			sb.WriteString(fmt.Sprintf("\n    Source: %s", cite.SourceURL))
		}
		if len(cite.Sections) > 0 {
			sectionNames := make([]string, len(cite.Sections))
			for i, s := range cite.Sections {
				sectionNames[i] = string(s)
			}
			sb.WriteString(fmt.Sprintf("\n    Cited in: %s", strings.Join(sectionNames, ", ")))
		}
		sb.WriteString("\n\n")
	}

	return sb.String()
}

// DriftCheckResult contains the result of checking for document drift.
type DriftCheckResult struct {
	SessionID        string
	DocumentID       string
	Status           string // "UP_TO_DATE" or "DRIFT_DETECTED"
	DriftedArtifacts []DriftedArtifact
	CheckedAt        time.Time
}

// DriftedArtifact represents an artifact that has drifted.
type DriftedArtifact struct {
	ArtifactID     string
	Title          string
	CitedVersion   int
	CurrentVersion int
	UpdatedAt      time.Time
}

// CheckDrift checks if cited research artifacts have been updated since document generation.
func (g *Generator) CheckDrift(ctx context.Context, doc *models.PRFAQDocument) (*DriftCheckResult, error) {
	if doc == nil {
		return nil, fmt.Errorf("document is nil")
	}

	result := &DriftCheckResult{
		SessionID:        doc.SessionID,
		DocumentID:       doc.ID,
		Status:           "UP_TO_DATE",
		DriftedArtifacts: []DriftedArtifact{},
		CheckedAt:        time.Now().UTC(),
	}

	// Check each citation for drift
	for _, cite := range doc.Citations {
		artifact, err := g.artifactStore.Get(ctx, cite.ArtifactID)
		if err != nil {
			continue
		}

		// Check if artifact was modified after document
		if artifact.ModifiedAt.After(doc.ModifiedAt) {
			result.DriftedArtifacts = append(result.DriftedArtifacts, DriftedArtifact{
				ArtifactID:     artifact.ID,
				Title:          artifact.Title,
				CitedVersion:   artifact.Version - 1, // Assume cited previous version
				CurrentVersion: artifact.Version,
				UpdatedAt:      artifact.ModifiedAt,
			})
		}
	}

	if len(result.DriftedArtifacts) > 0 {
		result.Status = "DRIFT_DETECTED"
	}

	return result, nil
}
