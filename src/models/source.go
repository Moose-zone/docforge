package models

import (
	"errors"
	"net/url"
	"time"
)

// SourceReference describes where research originated.
type SourceReference struct {
	URL          string       `json:"url,omitempty"`
	FilePath     string       `json:"filePath,omitempty"`
	SourceType   SourceType   `json:"sourceType"`
	AccessDate   time.Time    `json:"accessDate"`
	Availability Availability `json:"availability"`
}

// Validate checks if the source reference is valid.
func (s *SourceReference) Validate() error {
	if !s.SourceType.IsValid() {
		return errors.New("invalid source type")
	}

	if !s.Availability.IsValid() {
		return errors.New("invalid availability status")
	}

	// Web and document types require URL or file path
	switch s.SourceType {
	case SourceTypeWeb:
		if s.URL == "" {
			return errors.New("URL required for web source type")
		}
		if _, err := url.Parse(s.URL); err != nil {
			return errors.New("invalid URL format")
		}
	case SourceTypeDocument:
		if s.URL == "" && s.FilePath == "" {
			return errors.New("URL or file path required for document source type")
		}
	case SourceTypeInterview, SourceTypeObservation:
		// No URL/file path required
	}

	if s.AccessDate.IsZero() {
		return errors.New("access date is required")
	}

	return nil
}

// NewSourceReference creates a new source reference with defaults.
func NewSourceReference(sourceType SourceType) *SourceReference {
	return &SourceReference{
		SourceType:   sourceType,
		AccessDate:   time.Now(),
		Availability: AvailabilityUnknown,
	}
}
