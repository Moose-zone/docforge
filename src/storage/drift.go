package storage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/docforge/research/src/models"
)

// DriftDir is the directory for drift records.
const DriftDir = "drift"

// DriftRecordsFile is the filename for drift records.
const DriftRecordsFile = "records.json"

// DriftStore defines storage operations for drift records.
type DriftStore interface {
	// SaveDriftRecord adds or updates a drift record.
	SaveDriftRecord(ctx context.Context, record *models.DriftRecord) error

	// GetDriftRecords retrieves all drift records.
	GetDriftRecords(ctx context.Context) (*models.DriftRecords, error)

	// GetDriftRecordByLink retrieves a drift record by link ID.
	GetDriftRecordByLink(ctx context.Context, linkID string) (*models.DriftRecord, error)

	// GetDriftRecordsByDocument retrieves drift records for a document.
	GetDriftRecordsByDocument(ctx context.Context, documentPath string) ([]models.DriftRecord, error)

	// GetDriftRecordsByArtifact retrieves drift records for an artifact.
	GetDriftRecordsByArtifact(ctx context.Context, artifactID string) ([]models.DriftRecord, error)

	// GetUnacknowledgedDriftRecords retrieves all unacknowledged drift records.
	GetUnacknowledgedDriftRecords(ctx context.Context) ([]models.DriftRecord, error)

	// AcknowledgeDriftRecord marks a drift record as acknowledged.
	AcknowledgeDriftRecord(ctx context.Context, linkID string, acknowledgedBy string) error

	// DeleteDriftRecord removes a drift record.
	DeleteDriftRecord(ctx context.Context, linkID string) error

	// ClearAcknowledgedDriftRecords removes all acknowledged drift records.
	ClearAcknowledgedDriftRecords(ctx context.Context) error
}

// DriftPaths holds resolved paths for drift storage.
type DriftPaths struct {
	Root    string
	Records string
}

// NewDriftPaths creates a new DriftPaths instance.
func NewDriftPaths(baseDir string) *DriftPaths {
	root := filepath.Join(baseDir, RootDir, DriftDir)
	return &DriftPaths{
		Root:    root,
		Records: filepath.Join(root, DriftRecordsFile),
	}
}

// EnsureDriftDirectories creates drift storage directories.
func (p *DriftPaths) EnsureDriftDirectories() error {
	if err := os.MkdirAll(p.Root, 0755); err != nil {
		return fmt.Errorf("failed to create drift directory %s: %w", p.Root, err)
	}
	return nil
}

// FileDriftStore implements DriftStore using the filesystem.
type FileDriftStore struct {
	paths *DriftPaths
}

// NewFileDriftStore creates a new FileDriftStore.
func NewFileDriftStore(baseDir string) *FileDriftStore {
	return &FileDriftStore{
		paths: NewDriftPaths(baseDir),
	}
}

// Initialize ensures the drift directories exist.
func (s *FileDriftStore) Initialize(ctx context.Context) error {
	return s.paths.EnsureDriftDirectories()
}

// SaveDriftRecord adds or updates a drift record.
func (s *FileDriftStore) SaveDriftRecord(ctx context.Context, record *models.DriftRecord) error {
	records, err := s.loadRecords()
	if err != nil {
		return err
	}

	// Check if record exists and update or append
	found := false
	for i := range records.Records {
		if records.Records[i].LinkID == record.LinkID {
			records.Records[i] = *record
			found = true
			break
		}
	}
	if !found {
		records.Add(*record)
	}

	return s.saveRecords(records)
}

// GetDriftRecords retrieves all drift records.
func (s *FileDriftStore) GetDriftRecords(ctx context.Context) (*models.DriftRecords, error) {
	return s.loadRecords()
}

// GetDriftRecordByLink retrieves a drift record by link ID.
func (s *FileDriftStore) GetDriftRecordByLink(ctx context.Context, linkID string) (*models.DriftRecord, error) {
	records, err := s.loadRecords()
	if err != nil {
		return nil, err
	}
	return records.FindByLinkID(linkID), nil
}

// GetDriftRecordsByDocument retrieves drift records for a document.
func (s *FileDriftStore) GetDriftRecordsByDocument(ctx context.Context, documentPath string) ([]models.DriftRecord, error) {
	records, err := s.loadRecords()
	if err != nil {
		return nil, err
	}
	return records.GetByDocument(documentPath), nil
}

// GetDriftRecordsByArtifact retrieves drift records for an artifact.
func (s *FileDriftStore) GetDriftRecordsByArtifact(ctx context.Context, artifactID string) ([]models.DriftRecord, error) {
	records, err := s.loadRecords()
	if err != nil {
		return nil, err
	}
	return records.GetByArtifact(artifactID), nil
}

// GetUnacknowledgedDriftRecords retrieves all unacknowledged drift records.
func (s *FileDriftStore) GetUnacknowledgedDriftRecords(ctx context.Context) ([]models.DriftRecord, error) {
	records, err := s.loadRecords()
	if err != nil {
		return nil, err
	}
	return records.GetUnacknowledged(), nil
}

// AcknowledgeDriftRecord marks a drift record as acknowledged.
func (s *FileDriftStore) AcknowledgeDriftRecord(ctx context.Context, linkID string, acknowledgedBy string) error {
	records, err := s.loadRecords()
	if err != nil {
		return err
	}

	record := records.FindByLinkID(linkID)
	if record == nil {
		return fmt.Errorf("drift record not found for link %s", linkID)
	}

	now := time.Now()
	record.AcknowledgedAt = &now
	record.AcknowledgedBy = acknowledgedBy

	return s.saveRecords(records)
}

// DeleteDriftRecord removes a drift record.
func (s *FileDriftStore) DeleteDriftRecord(ctx context.Context, linkID string) error {
	records, err := s.loadRecords()
	if err != nil {
		return err
	}

	newRecords := make([]models.DriftRecord, 0, len(records.Records))
	for _, r := range records.Records {
		if r.LinkID != linkID {
			newRecords = append(newRecords, r)
		}
	}
	records.Records = newRecords

	return s.saveRecords(records)
}

// ClearAcknowledgedDriftRecords removes all acknowledged drift records.
func (s *FileDriftStore) ClearAcknowledgedDriftRecords(ctx context.Context) error {
	records, err := s.loadRecords()
	if err != nil {
		return err
	}

	// Keep only unacknowledged records
	records.Records = records.GetUnacknowledged()

	return s.saveRecords(records)
}

func (s *FileDriftStore) loadRecords() (*models.DriftRecords, error) {
	records := &models.DriftRecords{Records: []models.DriftRecord{}}

	if !fileExists(s.paths.Records) {
		return records, nil
	}

	if err := readJSON(s.paths.Records, records); err != nil {
		return nil, fmt.Errorf("failed to read drift records: %w", err)
	}

	return records, nil
}

func (s *FileDriftStore) saveRecords(records *models.DriftRecords) error {
	return writeJSON(s.paths.Records, records)
}
