// Package contracts defines the service interfaces for the PR/FAQ workflow.
// This file contains the workflow orchestration contracts.
package contracts

import (
	"context"
	"time"

	"github.com/docforge/research/src/models"
)

// WorkflowService orchestrates the complete PR/FAQ generation workflow.
type WorkflowService interface {
	// Start initiates a new PR/FAQ workflow from a writing prompt.
	// Returns the created session ID.
	// Error if prompt is invalid (< 50 chars) per FR-001.
	Start(ctx context.Context, prompt string) (sessionID string, err error)

	// GetStatus returns the current status of a workflow session.
	// Includes stage, progress percentage, and any errors.
	// Fulfills FR-009 (progress tracking).
	GetStatus(ctx context.Context, sessionID string) (*WorkflowStatus, error)

	// Cancel stops an in-progress workflow.
	Cancel(ctx context.Context, sessionID string) error

	// RegenerateSection regenerates a specific section without restarting workflow.
	// Fulfills FR-014.
	RegenerateSection(ctx context.Context, sessionID string, section models.PRFAQSection) error

	// GetDocument returns the generated PR/FAQ document.
	// Error if workflow is not complete.
	GetDocument(ctx context.Context, sessionID string) (*models.PRFAQDocument, error)

	// ListSessions returns all workflow sessions, optionally filtered by status.
	ListSessions(ctx context.Context, filter *SessionFilter) ([]*models.WorkflowSession, error)

	// CheckDrift checks if cited research artifacts have been updated since document generation.
	// Leverages existing 002-document-agents drift detection infrastructure.
	CheckDrift(ctx context.Context, sessionID string) (*DriftStatus, error)

	// GetArtifacts returns the research artifacts generated for a workflow session.
	// Fulfills FR-010 (allow users to view artifacts).
	GetArtifacts(ctx context.Context, sessionID string) ([]*models.Artifact, error)
}

// WorkflowStatus provides current workflow state for progress tracking.
type WorkflowStatus struct {
	SessionID   string
	Stage       models.WorkflowStage
	Progress    float64 // 0.0 to 1.0
	StageDetail string  // Human-readable stage description
	Error       *models.WorkflowError
	IsComplete  bool
}

// SessionFilter for listing workflow sessions.
type SessionFilter struct {
	Stage     *models.WorkflowStage
	Completed *bool
	Limit     int
	Offset    int
}

// ProgressCallback is called during workflow execution to report progress.
// Used for CLI streaming output.
type ProgressCallback func(status *WorkflowStatus)

// DriftStatus reports whether cited research has changed since document generation.
type DriftStatus struct {
	SessionID        string
	DocumentID       string
	Status           string // "UP_TO_DATE" or "DRIFT_DETECTED"
	DriftedArtifacts []DriftedArtifact
	CheckedAt        time.Time
}

// DriftedArtifact represents an artifact that has changed since being cited.
type DriftedArtifact struct {
	ArtifactID     string
	Title          string
	CitedVersion   int
	CurrentVersion int
	UpdatedAt      time.Time
}
