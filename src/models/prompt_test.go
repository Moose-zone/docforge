package models

import (
	"strings"
	"testing"
)

func TestWritingPrompt_Validation(t *testing.T) {
	tests := []struct {
		name    string
		prompt  *WritingPrompt
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid prompt",
			prompt: func() *WritingPrompt {
				p, _ := NewWritingPrompt(strings.Repeat("a", 50))
				return p
			}(),
			wantErr: false,
		},
		{
			name: "prompt too short",
			prompt: &WritingPrompt{
				ID:             "prm-12345678",
				Text:           "short",
				TargetAudience: "internal stakeholders",
			},
			wantErr: true,
			errMsg:  "at least 50 characters",
		},
		{
			name: "invalid ID prefix",
			prompt: &WritingPrompt{
				ID:             "xxx-12345678",
				Text:           strings.Repeat("a", 50),
				TargetAudience: "internal stakeholders",
			},
			wantErr: true,
			errMsg:  "must start with 'prm-'",
		},
		{
			name: "missing target audience",
			prompt: &WritingPrompt{
				ID:   "prm-12345678",
				Text: strings.Repeat("a", 50),
			},
			wantErr: true,
			errMsg:  "target audience is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.prompt.Validate()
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

func TestNewWritingPrompt(t *testing.T) {
	text := strings.Repeat("This is a test prompt for PR/FAQ generation. ", 3)

	prompt, err := NewWritingPrompt(text)
	if err != nil {
		t.Fatalf("NewWritingPrompt() error = %v", err)
	}

	if !strings.HasPrefix(prompt.ID, PromptIDPrefix) {
		t.Errorf("ID should start with %s, got %s", PromptIDPrefix, prompt.ID)
	}

	if prompt.Text != text {
		t.Errorf("Text = %v, want %v", prompt.Text, text)
	}

	if prompt.TargetAudience != DefaultTargetAudience {
		t.Errorf("TargetAudience = %v, want %v", prompt.TargetAudience, DefaultTargetAudience)
	}

	if prompt.CreatedAt.IsZero() {
		t.Error("CreatedAt should be set")
	}
}

func TestWritingPrompt_SetTargetAudience(t *testing.T) {
	prompt, _ := NewWritingPrompt(strings.Repeat("a", 50))

	// Set custom audience
	prompt.SetTargetAudience("executives")
	if prompt.TargetAudience != "executives" {
		t.Errorf("TargetAudience = %v, want executives", prompt.TargetAudience)
	}

	// Set empty should use default
	prompt.SetTargetAudience("")
	if prompt.TargetAudience != DefaultTargetAudience {
		t.Errorf("TargetAudience = %v, want %v", prompt.TargetAudience, DefaultTargetAudience)
	}
}
