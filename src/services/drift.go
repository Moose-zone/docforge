package services

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/storage"
)

// DriftService provides drift detection between research artifacts and documents.
type DriftService struct {
	logger      *slog.Logger
	driftStore  *storage.FileDriftStore
	linkStore   storage.LinkStore
	artStore    storage.ArtifactStore
}

// NewDriftService creates a new drift service.
func NewDriftService(baseDir string, logger *slog.Logger) *DriftService {
	if logger == nil {
		logger = slog.Default()
	}

	return &DriftService{
		logger:     logger,
		driftStore: storage.NewFileDriftStore(baseDir),
	}
}

// WithStores sets the artifact and link stores.
func (s *DriftService) WithStores(artStore storage.ArtifactStore, linkStore storage.LinkStore) *DriftService {
	s.artStore = artStore
	s.linkStore = linkStore
	return s
}

// DetectDriftOptions configures drift detection.
type DetectDriftOptions struct {
	// DocumentPath filters to a specific document.
	DocumentPath string
	// ArtifactID filters to a specific artifact.
	ArtifactID string
	// IncludeAcknowledged includes already acknowledged drift.
	IncludeAcknowledged bool
}

// DetectDrift scans for drift between artifacts and documents.
func (s *DriftService) DetectDrift(ctx context.Context, opts *DetectDriftOptions) ([]models.DriftRecord, error) {
	s.logger.Info("detecting drift",
		slog.String("document", opts.DocumentPath),
		slog.String("artifact", opts.ArtifactID),
	)

	if s.linkStore == nil || s.artStore == nil {
		return nil, fmt.Errorf("link and artifact stores are required for drift detection")
	}

	var links []*models.DocumentLink

	// Get links based on filters
	if opts.ArtifactID != "" {
		var err error
		links, err = s.linkStore.FindByArtifact(ctx, opts.ArtifactID)
		if err != nil {
			return nil, fmt.Errorf("failed to find links: %w", err)
		}
	} else if opts.DocumentPath != "" {
		var err error
		links, err = s.linkStore.FindByDocument(ctx, opts.DocumentPath)
		if err != nil {
			return nil, fmt.Errorf("failed to find links: %w", err)
		}
	} else {
		// Get all links - need to implement this
		return nil, fmt.Errorf("document path or artifact ID is required")
	}

	var driftRecords []models.DriftRecord

	// Check each link for drift
	for _, link := range links {
		// Get artifact
		artifact, err := s.artStore.Get(ctx, link.ArtifactID)
		if err != nil {
			s.logger.Warn("failed to get artifact",
				slog.String("id", link.ArtifactID),
				slog.Any("error", err),
			)
			continue
		}

		// Check if artifact version has changed
		if artifact.Version > link.ArtifactVersion {
			// Check if we already have a drift record
			existing, _ := s.driftStore.GetDriftRecordByLink(ctx, link.ID)
			if existing != nil {
				if !opts.IncludeAcknowledged && existing.IsAcknowledged() {
					continue
				}
				driftRecords = append(driftRecords, *existing)
				continue
			}

			// Create new drift record
			record := models.DriftRecord{
				LinkID:          link.ID,
				ArtifactID:      link.ArtifactID,
				ArtifactVersion: artifact.Version,
				DocumentPath:    link.DocumentID,
				SectionRef:      link.DocumentSection,
				DetectedAt:      time.Now(),
			}

			// Save drift record
			if err := s.driftStore.SaveDriftRecord(ctx, &record); err != nil {
				s.logger.Warn("failed to save drift record", slog.Any("error", err))
			}

			driftRecords = append(driftRecords, record)
		}
	}

	s.logger.Info("drift detection complete",
		slog.Int("records", len(driftRecords)),
	)

	return driftRecords, nil
}

// GetStatus returns the current drift status.
func (s *DriftService) GetStatus(ctx context.Context) (*DriftStatus, error) {
	records, err := s.driftStore.GetDriftRecords(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get drift records: %w", err)
	}

	status := &DriftStatus{
		TotalDrift:          len(records.Records),
		UnacknowledgedDrift: records.UnacknowledgedCount(),
		AcknowledgedDrift:   records.AcknowledgedCount(),
	}

	// Collect unique documents and artifacts
	docMap := make(map[string]bool)
	artMap := make(map[string]bool)
	for _, r := range records.Records {
		docMap[r.DocumentPath] = true
		artMap[r.ArtifactID] = true
	}

	for doc := range docMap {
		status.AffectedDocuments = append(status.AffectedDocuments, doc)
	}
	for art := range artMap {
		status.AffectedArtifacts = append(status.AffectedArtifacts, art)
	}

	return status, nil
}

// DriftStatus represents the current drift state.
type DriftStatus struct {
	// TotalDrift is the total number of drift records.
	TotalDrift int
	// UnacknowledgedDrift is the number of unacknowledged records.
	UnacknowledgedDrift int
	// AcknowledgedDrift is the number of acknowledged records.
	AcknowledgedDrift int
	// AffectedDocuments is the list of documents with drift.
	AffectedDocuments []string
	// AffectedArtifacts is the list of artifacts with drift.
	AffectedArtifacts []string
}

// Acknowledge marks a drift record as acknowledged.
func (s *DriftService) Acknowledge(ctx context.Context, linkID string, acknowledgedBy string) error {
	s.logger.Info("acknowledging drift",
		slog.String("link_id", linkID),
		slog.String("by", acknowledgedBy),
	)

	return s.driftStore.AcknowledgeDriftRecord(ctx, linkID, acknowledgedBy)
}

// GetUnacknowledged returns all unacknowledged drift records.
func (s *DriftService) GetUnacknowledged(ctx context.Context) ([]models.DriftRecord, error) {
	return s.driftStore.GetUnacknowledgedDriftRecords(ctx)
}

// GetByDocument returns drift records for a specific document.
func (s *DriftService) GetByDocument(ctx context.Context, documentPath string) ([]models.DriftRecord, error) {
	return s.driftStore.GetDriftRecordsByDocument(ctx, documentPath)
}

// GetByArtifact returns drift records for a specific artifact.
func (s *DriftService) GetByArtifact(ctx context.Context, artifactID string) ([]models.DriftRecord, error) {
	return s.driftStore.GetDriftRecordsByArtifact(ctx, artifactID)
}

// ClearAcknowledged removes all acknowledged drift records.
func (s *DriftService) ClearAcknowledged(ctx context.Context) error {
	return s.driftStore.ClearAcknowledgedDriftRecords(ctx)
}

// OnArtifactUpdate is called when an artifact is updated.
// This can be hooked into the research library's update flow.
func (s *DriftService) OnArtifactUpdate(ctx context.Context, artifactID string, newVersion int) error {
	if s.linkStore == nil {
		return nil
	}

	s.logger.Info("artifact updated, checking for drift",
		slog.String("artifact", artifactID),
		slog.Int("version", newVersion),
	)

	// Find all links to this artifact
	links, err := s.linkStore.FindByArtifact(ctx, artifactID)
	if err != nil {
		return fmt.Errorf("failed to find links: %w", err)
	}

	// Create drift records for any links with older versions
	for _, link := range links {
		if link.ArtifactVersion < newVersion {
			// Check if we already have a drift record
			existing, _ := s.driftStore.GetDriftRecordByLink(ctx, link.ID)
			if existing != nil {
				// Update the version
				existing.ArtifactVersion = newVersion
				existing.DetectedAt = time.Now()
				existing.AcknowledgedAt = nil // Reset acknowledgment
				existing.AcknowledgedBy = ""
				if err := s.driftStore.SaveDriftRecord(ctx, existing); err != nil {
					s.logger.Warn("failed to update drift record", slog.Any("error", err))
				}
				continue
			}

			// Create new drift record
			record := models.DriftRecord{
				LinkID:          link.ID,
				ArtifactID:      link.ArtifactID,
				ArtifactVersion: newVersion,
				DocumentPath:    link.DocumentID,
				SectionRef:      link.DocumentSection,
				DetectedAt:      time.Now(),
			}

			if err := s.driftStore.SaveDriftRecord(ctx, &record); err != nil {
				s.logger.Warn("failed to save drift record", slog.Any("error", err))
			}
		}
	}

	return nil
}
