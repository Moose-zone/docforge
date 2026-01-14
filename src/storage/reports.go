package storage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/docforge/research/src/models"
)

// ReportsDir is the directory for reports.
const ReportsDir = "reports"

// ConsistencyReportsDir is the subdirectory for consistency reports.
const ConsistencyReportsDir = "consistency"

// CoverageReportsDir is the subdirectory for coverage reports.
const CoverageReportsDir = "coverage"

// ReportStore defines storage operations for reports.
type ReportStore interface {
	// SaveConsistencyReport persists a consistency report.
	SaveConsistencyReport(ctx context.Context, report *models.ConsistencyReport) error

	// GetConsistencyReport retrieves a consistency report by ID.
	GetConsistencyReport(ctx context.Context, id string) (*models.ConsistencyReport, error)

	// ListConsistencyReports returns all consistency report IDs.
	ListConsistencyReports(ctx context.Context) ([]string, error)

	// GetLatestConsistencyReport retrieves the most recent consistency report for a document.
	GetLatestConsistencyReport(ctx context.Context, documentPath string) (*models.ConsistencyReport, error)

	// DeleteConsistencyReport removes a consistency report.
	DeleteConsistencyReport(ctx context.Context, id string) error

	// SaveCoverageReport persists a coverage report.
	SaveCoverageReport(ctx context.Context, report *models.CoverageReport) error

	// GetCoverageReport retrieves a coverage report by ID.
	GetCoverageReport(ctx context.Context, id string) (*models.CoverageReport, error)

	// ListCoverageReports returns all coverage report IDs.
	ListCoverageReports(ctx context.Context) ([]string, error)

	// GetLatestCoverageReport retrieves the most recent coverage report for a document.
	GetLatestCoverageReport(ctx context.Context, documentPath string) (*models.CoverageReport, error)

	// DeleteCoverageReport removes a coverage report.
	DeleteCoverageReport(ctx context.Context, id string) error
}

// ReportPaths holds resolved paths for report storage.
type ReportPaths struct {
	Root        string
	Consistency string
	Coverage    string
}

// NewReportPaths creates a new ReportPaths instance.
func NewReportPaths(baseDir string) *ReportPaths {
	root := filepath.Join(baseDir, RootDir, ReportsDir)
	return &ReportPaths{
		Root:        root,
		Consistency: filepath.Join(root, ConsistencyReportsDir),
		Coverage:    filepath.Join(root, CoverageReportsDir),
	}
}

// EnsureReportDirectories creates report storage directories.
func (p *ReportPaths) EnsureReportDirectories() error {
	dirs := []string{p.Root, p.Consistency, p.Coverage}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create report directory %s: %w", dir, err)
		}
	}
	return nil
}

// ConsistencyReportPath returns the path for a consistency report file.
func (p *ReportPaths) ConsistencyReportPath(id string) string {
	return filepath.Join(p.Consistency, id+".json")
}

// CoverageReportPath returns the path for a coverage report file.
func (p *ReportPaths) CoverageReportPath(id string) string {
	return filepath.Join(p.Coverage, id+".json")
}

// FileReportStore implements ReportStore using the filesystem.
type FileReportStore struct {
	paths *ReportPaths
}

// NewFileReportStore creates a new FileReportStore.
func NewFileReportStore(baseDir string) *FileReportStore {
	return &FileReportStore{
		paths: NewReportPaths(baseDir),
	}
}

// Initialize ensures the report directories exist.
func (s *FileReportStore) Initialize(ctx context.Context) error {
	return s.paths.EnsureReportDirectories()
}

// SaveConsistencyReport persists a consistency report.
func (s *FileReportStore) SaveConsistencyReport(ctx context.Context, report *models.ConsistencyReport) error {
	path := s.paths.ConsistencyReportPath(report.ID)
	return writeJSON(path, report)
}

// GetConsistencyReport retrieves a consistency report by ID.
func (s *FileReportStore) GetConsistencyReport(ctx context.Context, id string) (*models.ConsistencyReport, error) {
	path := s.paths.ConsistencyReportPath(id)
	var report models.ConsistencyReport
	if err := readJSON(path, &report); err != nil {
		return nil, fmt.Errorf("failed to read consistency report %s: %w", id, err)
	}
	return &report, nil
}

// ListConsistencyReports returns all consistency report IDs.
func (s *FileReportStore) ListConsistencyReports(ctx context.Context) ([]string, error) {
	files, err := listFiles(s.paths.Consistency, "*.json")
	if err != nil {
		return nil, fmt.Errorf("failed to list consistency reports: %w", err)
	}

	ids := make([]string, 0, len(files))
	for _, f := range files {
		id := strings.TrimSuffix(f, ".json")
		ids = append(ids, id)
	}
	return ids, nil
}

// GetLatestConsistencyReport retrieves the most recent consistency report for a document.
func (s *FileReportStore) GetLatestConsistencyReport(ctx context.Context, documentPath string) (*models.ConsistencyReport, error) {
	ids, err := s.ListConsistencyReports(ctx)
	if err != nil {
		return nil, err
	}

	var latest *models.ConsistencyReport
	for _, id := range ids {
		report, err := s.GetConsistencyReport(ctx, id)
		if err != nil {
			continue
		}
		if report.DocumentPath != documentPath {
			continue
		}
		if latest == nil || report.CheckedAt.After(latest.CheckedAt) {
			latest = report
		}
	}

	if latest == nil {
		return nil, fmt.Errorf("no consistency report found for document %s", documentPath)
	}
	return latest, nil
}

// DeleteConsistencyReport removes a consistency report.
func (s *FileReportStore) DeleteConsistencyReport(ctx context.Context, id string) error {
	path := s.paths.ConsistencyReportPath(id)
	return deleteFile(path)
}

// SaveCoverageReport persists a coverage report.
func (s *FileReportStore) SaveCoverageReport(ctx context.Context, report *models.CoverageReport) error {
	path := s.paths.CoverageReportPath(report.ID)
	return writeJSON(path, report)
}

// GetCoverageReport retrieves a coverage report by ID.
func (s *FileReportStore) GetCoverageReport(ctx context.Context, id string) (*models.CoverageReport, error) {
	path := s.paths.CoverageReportPath(id)
	var report models.CoverageReport
	if err := readJSON(path, &report); err != nil {
		return nil, fmt.Errorf("failed to read coverage report %s: %w", id, err)
	}
	return &report, nil
}

// ListCoverageReports returns all coverage report IDs.
func (s *FileReportStore) ListCoverageReports(ctx context.Context) ([]string, error) {
	files, err := listFiles(s.paths.Coverage, "*.json")
	if err != nil {
		return nil, fmt.Errorf("failed to list coverage reports: %w", err)
	}

	ids := make([]string, 0, len(files))
	for _, f := range files {
		id := strings.TrimSuffix(f, ".json")
		ids = append(ids, id)
	}
	return ids, nil
}

// GetLatestCoverageReport retrieves the most recent coverage report for a document.
func (s *FileReportStore) GetLatestCoverageReport(ctx context.Context, documentPath string) (*models.CoverageReport, error) {
	ids, err := s.ListCoverageReports(ctx)
	if err != nil {
		return nil, err
	}

	var latest *models.CoverageReport
	for _, id := range ids {
		report, err := s.GetCoverageReport(ctx, id)
		if err != nil {
			continue
		}
		if report.DocumentPath != documentPath {
			continue
		}
		if latest == nil || report.GeneratedAt.After(latest.GeneratedAt) {
			latest = report
		}
	}

	if latest == nil {
		return nil, fmt.Errorf("no coverage report found for document %s", documentPath)
	}
	return latest, nil
}

// DeleteCoverageReport removes a coverage report.
func (s *FileReportStore) DeleteCoverageReport(ctx context.Context, id string) error {
	path := s.paths.CoverageReportPath(id)
	return deleteFile(path)
}
