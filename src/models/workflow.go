// Package models defines the domain entities for the research library.
package models

import (
	"errors"
	"strings"
	"time"
)

// WorkflowSession represents a single PR/FAQ generation session.
// ID pattern: wfs-<8 hex chars>
type WorkflowSession struct {
	ID             string         `json:"id"`                       // wfs-xxxxxxxx
	PromptID       string         `json:"promptId"`                 // Reference to WritingPrompt
	Stage          WorkflowStage  `json:"stage"`                    // Current workflow stage
	Progress       float64        `json:"progress"`                 // 0.0 to 1.0
	StageStartedAt time.Time      `json:"stageStartedAt"`           // When current stage began
	CreatedAt      time.Time      `json:"createdAt"`                // When session was created
	CompletedAt    *time.Time     `json:"completedAt,omitempty"`    // When workflow completed
	Error          *WorkflowError `json:"error,omitempty"`          // Error if workflow failed

	// References to generated artifacts
	ResearchTopics []ResearchTopic `json:"researchTopics"`          // Identified research topics
	ArtifactIDs    []string        `json:"artifactIds"`             // Generated art-xxxxxxxx IDs
	DocumentID     string          `json:"documentId,omitempty"`    // Generated prfaq-xxxxxxxx ID
}

// Validate checks if the WorkflowSession is valid.
func (s *WorkflowSession) Validate() error {
	if s.ID == "" {
		return errors.New("session ID is required")
	}
	if !strings.HasPrefix(s.ID, SessionIDPrefix) {
		return errors.New("session ID must start with 'wfs-'")
	}
	if len(s.ID) != len(SessionIDPrefix)+8 {
		return errors.New("session ID must be 12 characters (wfs- + 8 hex chars)")
	}
	if s.PromptID == "" {
		return errors.New("prompt ID is required")
	}
	if !strings.HasPrefix(s.PromptID, PromptIDPrefix) {
		return errors.New("prompt ID must start with 'prm-'")
	}
	if !s.Stage.IsValid() {
		return errors.New("invalid workflow stage")
	}
	if s.Progress < 0 || s.Progress > 1 {
		return errors.New("progress must be between 0.0 and 1.0")
	}
	if s.CreatedAt.IsZero() {
		return errors.New("created at timestamp is required")
	}
	return nil
}

// NewWorkflowSession creates a new WorkflowSession with generated ID.
func NewWorkflowSession(promptID string) (*WorkflowSession, error) {
	id, err := GenerateSessionID()
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	session := &WorkflowSession{
		ID:             id,
		PromptID:       promptID,
		Stage:          WorkflowStagePromptAnalysis,
		Progress:       0.0,
		StageStartedAt: now,
		CreatedAt:      now,
		ResearchTopics: []ResearchTopic{},
		ArtifactIDs:    []string{},
	}

	if err := session.Validate(); err != nil {
		return nil, err
	}

	return session, nil
}

// IsComplete returns true if the workflow has finished (success or failure).
func (s *WorkflowSession) IsComplete() bool {
	return s.Stage == WorkflowStageComplete || s.Stage == WorkflowStageFailed
}

// SetStage transitions the workflow to a new stage.
func (s *WorkflowSession) SetStage(stage WorkflowStage, progress float64) {
	s.Stage = stage
	s.Progress = progress
	s.StageStartedAt = time.Now().UTC()

	if stage == WorkflowStageComplete || stage == WorkflowStageFailed {
		now := time.Now().UTC()
		s.CompletedAt = &now
	}
}

// SetError marks the workflow as failed with an error.
func (s *WorkflowSession) SetError(err error) {
	s.Error = &WorkflowError{
		Stage:     s.Stage,
		Message:   err.Error(),
		Timestamp: time.Now().UTC(),
	}
	s.SetStage(WorkflowStageFailed, s.Progress)
}

// WorkflowError contains error information when a workflow fails.
type WorkflowError struct {
	Stage     WorkflowStage `json:"stage"`           // Stage where error occurred
	Message   string        `json:"message"`         // Error message
	Code      string        `json:"code,omitempty"`  // Optional error code
	Timestamp time.Time     `json:"timestamp"`       // When error occurred
}

// ResearchTopic represents a topic identified from prompt analysis requiring research.
type ResearchTopic struct {
	Topic       string   `json:"topic"`       // Topic name
	Queries     []string `json:"queries"`     // Search queries to execute
	Priority    int      `json:"priority"`    // 1 = highest priority
	ArtifactIDs []string `json:"artifactIds"` // Generated artifact IDs
}

// NewResearchTopic creates a new ResearchTopic.
func NewResearchTopic(topic string, queries []string, priority int) *ResearchTopic {
	return &ResearchTopic{
		Topic:       topic,
		Queries:     queries,
		Priority:    priority,
		ArtifactIDs: []string{},
	}
}
