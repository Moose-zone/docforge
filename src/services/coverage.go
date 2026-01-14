package services

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/parser"
	"github.com/docforge/research/src/storage"
)

// CoverageService provides research coverage analysis for documents.
type CoverageService struct {
	logger        *slog.Logger
	linkStore     storage.LinkStore
	reportStore   *storage.FileReportStore
	artifactStore storage.ArtifactStore
	qualityStore  storage.QualityScoreStore
}

// NewCoverageService creates a new coverage service.
func NewCoverageService(baseDir string, logger *slog.Logger) *CoverageService {
	if logger == nil {
		logger = slog.Default()
	}

	return &CoverageService{
		logger:      logger,
		reportStore: storage.NewFileReportStore(baseDir),
	}
}

// WithLinkStore sets the link store.
func (s *CoverageService) WithLinkStore(linkStore storage.LinkStore) *CoverageService {
	s.linkStore = linkStore
	return s
}

// WithArtifactStore sets the artifact store for fetching artifact details.
func (s *CoverageService) WithArtifactStore(store storage.ArtifactStore) *CoverageService {
	s.artifactStore = store
	return s
}

// WithQualityStore sets the quality store for fetching quality scores.
func (s *CoverageService) WithQualityStore(store storage.QualityScoreStore) *CoverageService {
	s.qualityStore = store
	return s
}

// CoverageOptions configures coverage reporting.
type CoverageOptions struct {
	// Threshold sets the minimum coverage percentage required.
	Threshold *float64
	// IncludeInherited includes inherited coverage in calculations.
	IncludeInherited bool
}

// GetCoverage generates a coverage report for a document.
func (s *CoverageService) GetCoverage(ctx context.Context, documentPath string, opts *CoverageOptions) (*models.CoverageReport, error) {
	start := time.Now()

	s.logger.Info("generating coverage report",
		slog.String("path", documentPath),
	)

	// Parse the document
	p := parser.New()
	doc, err := p.ParseFile(documentPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse document: %w", err)
	}

	// Get document links and artifact info
	sectionLinks := make(map[string]int)
	sectionArtifacts := make(map[string][]models.LinkedArtifactInfo)
	if s.linkStore != nil {
		links, err := s.linkStore.FindByDocument(ctx, documentPath)
		if err != nil {
			s.logger.Warn("failed to get document links", slog.Any("error", err))
		} else {
			for _, link := range links {
				sectionLinks[link.DocumentSection]++

				// Fetch artifact info with quality score
				if s.artifactStore != nil {
					artifact, err := s.artifactStore.Get(ctx, link.ArtifactID)
					if err == nil {
						info := models.LinkedArtifactInfo{
							ArtifactID: artifact.ID,
							Title:      artifact.Title,
							Confidence: artifact.Confidence,
						}

						// Fetch quality score if available
						if s.qualityStore != nil {
							qualityData, err := s.qualityStore.Get(ctx, link.ArtifactID)
							if err == nil && qualityData.HasScore() {
								info.QualityScore = &qualityData.CurrentScore.Value
							}
						}

						sectionArtifacts[link.DocumentSection] = append(
							sectionArtifacts[link.DocumentSection], info)
					}
				}
			}
		}
	}

	// Analyze each section
	var sectionDetails []models.SectionCoverage

	// Build parent chain for inherited coverage
	parentCoverage := make(map[int]bool) // depth -> has coverage

	for _, section := range doc.Sections {
		linkCount := sectionLinks[section.Ref]

		// Determine coverage source
		var coverageSource models.CoverageSource
		var isCovered bool

		if linkCount > 0 {
			coverageSource = models.CoverageSourceDirect
			isCovered = true
			// Mark this depth as covered for children
			parentCoverage[section.Depth] = true
		} else if opts.IncludeInherited {
			// Check if any parent has coverage
			for depth := section.Depth - 1; depth >= 1; depth-- {
				if parentCoverage[depth] {
					coverageSource = models.CoverageSourceInherited
					isCovered = true
					break
				}
			}
		}

		if !isCovered {
			coverageSource = models.CoverageSourceNone
		}

		sectionDetails = append(sectionDetails, models.SectionCoverage{
			SectionRef:          section.Ref,
			Depth:               section.Depth,
			IsCovered:           isCovered,
			CoverageSource:      coverageSource,
			LinkedArtifactCount: linkCount,
			LinkedArtifacts:     sectionArtifacts[section.Ref],
		})
	}

	// Generate report ID
	reportID := fmt.Sprintf("covrpt-%08x", time.Now().UnixNano()&0xFFFFFFFF)

	report := &models.CoverageReport{
		ID:             reportID,
		DocumentPath:   documentPath,
		GeneratedAt:    time.Now(),
		SectionDetails: sectionDetails,
	}

	// Set threshold if provided
	if opts.Threshold != nil {
		report.Threshold = opts.Threshold
	}

	// Calculate coverage metrics
	report.CalculateCoverage()

	// Save report
	if err := s.reportStore.SaveCoverageReport(ctx, report); err != nil {
		s.logger.Warn("failed to save coverage report", slog.Any("error", err))
	}

	s.logger.Info("coverage report generated",
		slog.String("path", documentPath),
		slog.Float64("coverage", report.CoveragePercentage),
		slog.Duration("duration", time.Since(start)),
	)

	return report, nil
}

// GetLatestReport retrieves the most recent coverage report for a document.
func (s *CoverageService) GetLatestReport(ctx context.Context, documentPath string) (*models.CoverageReport, error) {
	return s.reportStore.GetLatestCoverageReport(ctx, documentPath)
}

// ListReports returns all coverage report IDs.
func (s *CoverageService) ListReports(ctx context.Context) ([]string, error) {
	return s.reportStore.ListCoverageReports(ctx)
}

// CheckThreshold returns true if the document meets the coverage threshold.
func (s *CoverageService) CheckThreshold(ctx context.Context, documentPath string, threshold float64) (bool, *models.CoverageReport, error) {
	opts := &CoverageOptions{
		Threshold:        &threshold,
		IncludeInherited: true,
	}

	report, err := s.GetCoverage(ctx, documentPath, opts)
	if err != nil {
		return false, nil, err
	}

	return report.ThresholdMet, report, nil
}

// GetUncoveredSections returns sections without research coverage.
func (s *CoverageService) GetUncoveredSections(ctx context.Context, documentPath string) ([]string, error) {
	opts := &CoverageOptions{
		IncludeInherited: false,
	}

	report, err := s.GetCoverage(ctx, documentPath, opts)
	if err != nil {
		return nil, err
	}

	return report.UncoveredSections, nil
}

// CompareCoverage compares coverage between two reports.
func CompareCoverage(old, new *models.CoverageReport) *CoverageComparison {
	return &CoverageComparison{
		OldCoverage:     old.CoveragePercentage,
		NewCoverage:     new.CoveragePercentage,
		Delta:           new.CoveragePercentage - old.CoveragePercentage,
		OldUncovered:    len(old.UncoveredSections),
		NewUncovered:    len(new.UncoveredSections),
		UncoveredDelta:  len(new.UncoveredSections) - len(old.UncoveredSections),
		Improved:        new.CoveragePercentage > old.CoveragePercentage,
	}
}

// CoverageComparison represents a comparison between two coverage reports.
type CoverageComparison struct {
	// OldCoverage is the previous coverage percentage.
	OldCoverage float64
	// NewCoverage is the new coverage percentage.
	NewCoverage float64
	// Delta is the change in coverage.
	Delta float64
	// OldUncovered is the previous count of uncovered sections.
	OldUncovered int
	// NewUncovered is the new count of uncovered sections.
	NewUncovered int
	// UncoveredDelta is the change in uncovered sections.
	UncoveredDelta int
	// Improved is true if coverage improved.
	Improved bool
}
