package models

import (
	"strings"
	"testing"
)

func TestWorkflowSession_Validation(t *testing.T) {
	tests := []struct {
		name    string
		session *WorkflowSession
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid session",
			session: func() *WorkflowSession {
				s, _ := NewWorkflowSession("prm-12345678")
				return s
			}(),
			wantErr: false,
		},
		{
			name: "invalid session ID prefix",
			session: &WorkflowSession{
				ID:       "xxx-12345678",
				PromptID: "prm-12345678",
				Stage:    WorkflowStagePromptAnalysis,
			},
			wantErr: true,
			errMsg:  "must start with 'wfs-'",
		},
		{
			name: "invalid prompt ID prefix",
			session: &WorkflowSession{
				ID:       "wfs-12345678",
				PromptID: "xxx-12345678",
				Stage:    WorkflowStagePromptAnalysis,
			},
			wantErr: true,
			errMsg:  "must start with 'prm-'",
		},
		{
			name: "invalid progress",
			session: &WorkflowSession{
				ID:       "wfs-12345678",
				PromptID: "prm-12345678",
				Stage:    WorkflowStagePromptAnalysis,
				Progress: 1.5, // Invalid: > 1.0
			},
			wantErr: true,
			errMsg:  "between 0.0 and 1.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.session.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && err != nil && tt.errMsg != "" {
				if !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("Validate() error = %v, want error containing %v", err, tt.errMsg)
				}
			}
		})
	}
}

func TestNewWorkflowSession(t *testing.T) {
	promptID := "prm-12345678"

	session, err := NewWorkflowSession(promptID)
	if err != nil {
		t.Fatalf("NewWorkflowSession() error = %v", err)
	}

	if !strings.HasPrefix(session.ID, SessionIDPrefix) {
		t.Errorf("ID should start with %s, got %s", SessionIDPrefix, session.ID)
	}

	if session.PromptID != promptID {
		t.Errorf("PromptID = %v, want %v", session.PromptID, promptID)
	}

	if session.Stage != WorkflowStagePromptAnalysis {
		t.Errorf("Stage = %v, want %v", session.Stage, WorkflowStagePromptAnalysis)
	}

	if session.Progress != 0.0 {
		t.Errorf("Progress = %v, want 0.0", session.Progress)
	}
}

func TestWorkflowSession_IsComplete(t *testing.T) {
	session, _ := NewWorkflowSession("prm-12345678")

	// Not complete initially
	if session.IsComplete() {
		t.Error("New session should not be complete")
	}

	// Complete after success
	session.SetStage(WorkflowStageComplete, 1.0)
	if !session.IsComplete() {
		t.Error("Session should be complete after WorkflowStageComplete")
	}

	// Complete after failure
	session2, _ := NewWorkflowSession("prm-12345678")
	session2.SetStage(WorkflowStageFailed, 0.5)
	if !session2.IsComplete() {
		t.Error("Session should be complete after WorkflowStageFailed")
	}
}

func TestWorkflowSession_SetStage(t *testing.T) {
	session, _ := NewWorkflowSession("prm-12345678")

	session.SetStage(WorkflowStageResearchGather, 0.5)

	if session.Stage != WorkflowStageResearchGather {
		t.Errorf("Stage = %v, want %v", session.Stage, WorkflowStageResearchGather)
	}

	if session.Progress != 0.5 {
		t.Errorf("Progress = %v, want 0.5", session.Progress)
	}

	if session.StageStartedAt.IsZero() {
		t.Error("StageStartedAt should be set")
	}
}

func TestWorkflowStage_IsValid(t *testing.T) {
	validStages := []WorkflowStage{
		WorkflowStagePromptAnalysis,
		WorkflowStageResearchPlan,
		WorkflowStageResearchGather,
		WorkflowStageResearchScore,
		WorkflowStageDocumentBuild,
		WorkflowStageCitationGen,
		WorkflowStageComplete,
		WorkflowStageFailed,
	}

	for _, stage := range validStages {
		if !stage.IsValid() {
			t.Errorf("Stage %v should be valid", stage)
		}
	}

	invalidStage := WorkflowStage("invalid_stage")
	if invalidStage.IsValid() {
		t.Error("Invalid stage should not be valid")
	}
}
