package llm

import (
	"fmt"
)

// ProviderError represents an error from an LLM provider.
type ProviderError struct {
	// Provider is the provider name.
	Provider string

	// StatusCode is the HTTP status code.
	StatusCode int

	// Message is the error message.
	Message string

	// Type is the error type from the provider.
	Type string

	// Code is the error code from the provider.
	Code string
}

func (e *ProviderError) Error() string {
	if e.Type != "" {
		return fmt.Sprintf("%s error (%d): %s - %s", e.Provider, e.StatusCode, e.Type, e.Message)
	}
	return fmt.Sprintf("%s error (%d): %s", e.Provider, e.StatusCode, e.Message)
}

// IsRateLimited returns true if this is a rate limit error.
func (e *ProviderError) IsRateLimited() bool {
	return e.StatusCode == 429
}

// IsAuthError returns true if this is an authentication error.
func (e *ProviderError) IsAuthError() bool {
	return e.StatusCode == 401 || e.StatusCode == 403
}

// IsServerError returns true if this is a server error.
func (e *ProviderError) IsServerError() bool {
	return e.StatusCode >= 500
}

// IsRetryable returns true if the error should be retried.
func (e *ProviderError) IsRetryable() bool {
	return e.IsRateLimited() || e.IsServerError()
}

// ConfigError represents a configuration error.
type ConfigError struct {
	Message string
}

func (e *ConfigError) Error() string {
	return fmt.Sprintf("configuration error: %s", e.Message)
}

// ContentFilterError represents a content filter rejection.
type ContentFilterError struct {
	Provider string
	Reason   string
}

func (e *ContentFilterError) Error() string {
	return fmt.Sprintf("%s content filter: %s", e.Provider, e.Reason)
}

// ContextLengthError represents a context length exceeded error.
type ContextLengthError struct {
	Provider  string
	Requested int
	Maximum   int
}

func (e *ContextLengthError) Error() string {
	return fmt.Sprintf("%s: context length %d exceeds maximum %d", e.Provider, e.Requested, e.Maximum)
}

// InvalidModelError represents an invalid model error.
type InvalidModelError struct {
	Provider string
	Model    string
}

func (e *InvalidModelError) Error() string {
	return fmt.Sprintf("%s: invalid model '%s'", e.Provider, e.Model)
}

// TimeoutError represents a request timeout.
type TimeoutError struct {
	Provider string
	Duration string
}

func (e *TimeoutError) Error() string {
	return fmt.Sprintf("%s: request timed out after %s", e.Provider, e.Duration)
}

// WrapProviderError wraps an error with provider context.
func WrapProviderError(provider string, err error) error {
	if provErr, ok := err.(*ProviderError); ok {
		provErr.Provider = provider
		return provErr
	}
	return &ProviderError{
		Provider: provider,
		Message:  err.Error(),
	}
}
