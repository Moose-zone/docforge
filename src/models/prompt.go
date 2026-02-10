// Package models defines the domain entities for the research library.
package models

import (
	"errors"
	"strings"
	"time"
)

// MinPromptLength is the minimum required length for a writing prompt (FR-001).
const MinPromptLength = 50

// DefaultTargetAudience is the default audience when not specified (FR-016).
const DefaultTargetAudience = "internal stakeholders"

// WritingPrompt represents the initial user input that starts a PR/FAQ workflow.
// ID pattern: prm-<8 hex chars>
type WritingPrompt struct {
	ID             string    `json:"id"`                       // prm-xxxxxxxx
	Text           string    `json:"text"`                     // Raw prompt text (min 50 chars)
	TargetAudience string    `json:"targetAudience"`           // e.g., "internal stakeholders", "executives"
	CreatedAt      time.Time `json:"createdAt"`                // When the prompt was created
	Author         string    `json:"author,omitempty"`         // Optional author identifier
}

// Validate checks if the WritingPrompt is valid.
func (p *WritingPrompt) Validate() error {
	if p.ID == "" {
		return errors.New("prompt ID is required")
	}
	if !strings.HasPrefix(p.ID, PromptIDPrefix) {
		return errors.New("prompt ID must start with 'prm-'")
	}
	if len(p.ID) != len(PromptIDPrefix)+8 {
		return errors.New("prompt ID must be 12 characters (prm- + 8 hex chars)")
	}
	if len(strings.TrimSpace(p.Text)) < MinPromptLength {
		return errors.New("prompt text must be at least 50 characters")
	}
	if p.TargetAudience == "" {
		return errors.New("target audience is required")
	}
	if p.CreatedAt.IsZero() {
		return errors.New("created at timestamp is required")
	}
	return nil
}

// NewWritingPrompt creates a new WritingPrompt with generated ID and defaults.
func NewWritingPrompt(text string) (*WritingPrompt, error) {
	id, err := GeneratePromptID()
	if err != nil {
		return nil, err
	}

	prompt := &WritingPrompt{
		ID:             id,
		Text:           text,
		TargetAudience: DefaultTargetAudience,
		CreatedAt:      time.Now().UTC(),
	}

	if err := prompt.Validate(); err != nil {
		return nil, err
	}

	return prompt, nil
}

// SetTargetAudience sets the target audience, using the default if empty.
func (p *WritingPrompt) SetTargetAudience(audience string) {
	if audience == "" {
		p.TargetAudience = DefaultTargetAudience
	} else {
		p.TargetAudience = audience
	}
}
