package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/docforge/research/src/llm"
	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/parser"
	"github.com/docforge/research/src/storage"
)

// ConsistencyService provides document-to-research consistency checking.
type ConsistencyService struct {
	logger       *slog.Logger
	linkStore    storage.LinkStore
	artStore     storage.ArtifactStore
	qualityStore storage.QualityScoreStore
	reportStore  *storage.FileReportStore
	llmProvider  llm.Provider
	llmConfig    *llm.Config
}

// NewConsistencyService creates a new consistency service.
func NewConsistencyService(baseDir string, logger *slog.Logger) (*ConsistencyService, error) {
	if logger == nil {
		logger = slog.Default()
	}

	// Load LLM config from environment
	llmConfig := llm.LoadFromEnv()

	return &ConsistencyService{
		logger:      logger,
		reportStore: storage.NewFileReportStore(baseDir),
		llmConfig:   llmConfig,
	}, nil
}

// WithLLMProvider sets a custom LLM provider.
func (s *ConsistencyService) WithLLMProvider(provider llm.Provider) *ConsistencyService {
	s.llmProvider = provider
	return s
}

// WithStores sets the artifact and link stores.
func (s *ConsistencyService) WithStores(artStore storage.ArtifactStore, linkStore storage.LinkStore) *ConsistencyService {
	s.artStore = artStore
	s.linkStore = linkStore
	return s
}

// WithQualityStore sets the quality score store for fetching artifact quality scores.
func (s *ConsistencyService) WithQualityStore(store storage.QualityScoreStore) *ConsistencyService {
	s.qualityStore = store
	return s
}

// ConsistencyCheckOptions configures consistency checking.
type ConsistencyCheckOptions struct {
	// Sections filters to specific sections.
	Sections []string
	// LLMProvider overrides the default provider.
	LLMProvider string
	// Model overrides the default model.
	Model string
}

// Check performs consistency analysis on a document.
func (s *ConsistencyService) Check(ctx context.Context, documentPath string, opts *ConsistencyCheckOptions) (*models.ConsistencyReport, error) {
	start := time.Now()

	s.logger.Info("checking document consistency",
		slog.String("path", documentPath),
	)

	// Parse the document
	p := parser.New()
	doc, err := p.ParseFile(documentPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse document: %w", err)
	}

	// Get LLM provider
	provider := s.llmProvider
	if provider == nil {
		// Create provider from config
		if opts != nil && opts.LLMProvider != "" {
			s.llmConfig.Provider = opts.LLMProvider
		}
		if opts != nil && opts.Model != "" {
			s.llmConfig.Model = opts.Model
		}

		var err error
		provider, err = llm.NewProvider(s.llmConfig)
		if err != nil {
			return nil, fmt.Errorf("failed to create LLM provider: %w", err)
		}
		defer provider.Close()
	}

	// Get document links (if stores are configured)
	sectionLinks := make(map[string][]*models.DocumentLink)
	if s.linkStore != nil {
		links, err := s.linkStore.FindByDocument(ctx, documentPath)
		if err != nil {
			s.logger.Warn("failed to get document links", slog.Any("error", err))
		} else {
			for _, link := range links {
				sectionLinks[link.DocumentSection] = append(sectionLinks[link.DocumentSection], link)
			}
		}
	}

	// Analyze each section
	var sectionResults []models.SectionConsistency

	for _, section := range doc.Sections {
		// Filter sections if specified
		if len(opts.Sections) > 0 && !containsSection(opts.Sections, section.Ref) {
			continue
		}

		sectionContent := string(doc.GetSectionBody(&section))
		links := sectionLinks[section.Ref]

		// Get linked artifacts with quality scores
		var artifacts []*models.Artifact
		var artifactIDs []string
		var artifactDetails []models.LinkedArtifactInfo
		if s.artStore != nil {
			for _, link := range links {
				art, err := s.artStore.Get(ctx, link.ArtifactID)
				if err != nil {
					s.logger.Warn("failed to get artifact",
						slog.String("id", link.ArtifactID),
						slog.Any("error", err),
					)
					continue
				}
				artifacts = append(artifacts, art)
				artifactIDs = append(artifactIDs, link.ArtifactID)

				// Build artifact details with quality score
				info := models.LinkedArtifactInfo{
					ArtifactID: art.ID,
					Title:      art.Title,
					Confidence: art.Confidence,
				}

				// Fetch quality score if available
				if s.qualityStore != nil {
					qualityData, err := s.qualityStore.Get(ctx, link.ArtifactID)
					if err == nil && qualityData.HasScore() {
						info.QualityScore = &qualityData.CurrentScore.Value
					}
				}

				artifactDetails = append(artifactDetails, info)
			}
		}

		// Analyze section consistency
		sectionConsistency := s.analyzeSection(ctx, provider, section.Ref, sectionContent, artifacts, artifactIDs, artifactDetails)
		sectionResults = append(sectionResults, sectionConsistency)
	}

	// Calculate overall score
	var totalScore float64
	for _, sc := range sectionResults {
		totalScore += sc.ConsistencyScore
	}
	overallScore := 0.0
	if len(sectionResults) > 0 {
		overallScore = totalScore / float64(len(sectionResults))
	}

	// Generate report ID
	reportID := fmt.Sprintf("conrpt-%08x", time.Now().UnixNano()&0xFFFFFFFF)

	report := &models.ConsistencyReport{
		ID:           reportID,
		DocumentPath: documentPath,
		CheckedAt:    time.Now(),
		OverallScore: overallScore,
		Sections:     sectionResults,
		LLMProvider:  provider.Name(),
		ModelUsed:    s.llmConfig.Model,
	}

	// Save report
	if err := s.reportStore.SaveConsistencyReport(ctx, report); err != nil {
		s.logger.Warn("failed to save consistency report", slog.Any("error", err))
	}

	s.logger.Info("consistency check complete",
		slog.String("path", documentPath),
		slog.Float64("score", overallScore),
		slog.Int("sections", len(sectionResults)),
		slog.Duration("duration", time.Since(start)),
	)

	return report, nil
}

func (s *ConsistencyService) analyzeSection(
	ctx context.Context,
	provider llm.Provider,
	sectionRef string,
	sectionContent string,
	artifacts []*models.Artifact,
	artifactIDs []string,
	artifactDetails []models.LinkedArtifactInfo,
) models.SectionConsistency {
	result := models.SectionConsistency{
		SectionRef:            sectionRef,
		LinkedArtifacts:       artifactIDs,
		LinkedArtifactDetails: artifactDetails,
	}

	// If no artifacts linked, mark as uncovered
	if len(artifacts) == 0 {
		result.Status = models.ConsistencyStatusUncovered
		result.ConsistencyScore = 0
		return result
	}

	// Build research content
	var researchContent strings.Builder
	for i, art := range artifacts {
		researchContent.WriteString(fmt.Sprintf("### Research %d: %s\n", i+1, art.Title))
		researchContent.WriteString(art.Content)
		researchContent.WriteString("\n\n")
	}

	// Call LLM to analyze consistency
	issues, score, err := s.callLLMForConsistency(ctx, provider, sectionContent, researchContent.String(), artifactIDs)
	if err != nil {
		s.logger.Warn("LLM consistency check failed",
			slog.String("section", sectionRef),
			slog.Any("error", err),
		)
		result.Status = models.ConsistencyStatusWarning
		result.ConsistencyScore = 0.5
		return result
	}

	result.Issues = issues
	result.ConsistencyScore = score

	// Determine status
	if len(issues) == 0 {
		result.Status = models.ConsistencyStatusConsistent
	} else {
		hasErrors := false
		for _, issue := range issues {
			if issue.Severity == models.SeverityError {
				hasErrors = true
				break
			}
		}
		if hasErrors {
			result.Status = models.ConsistencyStatusInconsistent
		} else {
			result.Status = models.ConsistencyStatusWarning
		}
	}

	return result
}

func (s *ConsistencyService) callLLMForConsistency(
	ctx context.Context,
	provider llm.Provider,
	documentContent string,
	researchContent string,
	artifactIDs []string,
) ([]models.ConsistencyIssue, float64, error) {
	systemPrompt := `You are a document consistency analyzer. Your task is to compare document content against linked research artifacts and identify any inconsistencies.

Analyze the document section for:
1. CONTRADICTION: Claims that directly conflict with research
2. OUTDATED: Information that research shows has been superseded
3. UNSUPPORTED: Claims made without supporting research
4. CONFLICT: Cases where multiple research sources conflict

Respond with a JSON object:
{
  "score": 0.0-1.0 (consistency score, 1.0 = fully consistent),
  "issues": [
    {
      "type": "contradiction|outdated|unsupported|conflict",
      "severity": "error|warning|info",
      "documentExcerpt": "relevant text from document",
      "researchExcerpt": "relevant text from research",
      "explanation": "explanation of the issue",
      "artifactId": "the artifact ID containing the contradicting information"
    }
  ]
}

If no issues found, return {"score": 1.0, "issues": []}`

	userPrompt := fmt.Sprintf(`## Document Section:
%s

## Linked Research:
%s

Artifact IDs available: %v

Analyze the document section for consistency with the research. Return JSON only.`,
		documentContent, researchContent, artifactIDs)

	req := &llm.CompletionRequest{
		SystemPrompt: systemPrompt,
		Messages: []llm.Message{
			llm.UserMessage(userPrompt),
		},
		MaxTokens:   2048,
		Temperature: 0.0,
	}

	resp, err := provider.Complete(ctx, req)
	if err != nil {
		return nil, 0, fmt.Errorf("LLM request failed: %w", err)
	}

	// Parse response
	var result struct {
		Score  float64                   `json:"score"`
		Issues []models.ConsistencyIssue `json:"issues"`
	}

	// Try to extract JSON from response
	content := resp.Content
	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}")
	if start >= 0 && end > start {
		content = content[start : end+1]
	}

	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return nil, 0.5, fmt.Errorf("failed to parse LLM response: %w", err)
	}

	return result.Issues, result.Score, nil
}

func containsSection(sections []string, ref string) bool {
	for _, s := range sections {
		if s == ref {
			return true
		}
	}
	return false
}
