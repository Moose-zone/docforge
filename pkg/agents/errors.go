package agents

import (
	"errors"
	"fmt"
)

// Standard error codes that map to CLI exit codes.
const (
	// ExitSuccess indicates successful execution.
	ExitSuccess = 0

	// ExitValidationError indicates style validation found errors.
	ExitValidationError = 1

	// ExitConsistencyError indicates consistency issues were found.
	ExitConsistencyError = 2

	// ExitDriftDetected indicates unacknowledged drift was detected.
	ExitDriftDetected = 3

	// ExitCoverageBelowThreshold indicates coverage is below the specified threshold.
	ExitCoverageBelowThreshold = 4

	// ExitConfigError indicates a configuration error.
	ExitConfigError = 10

	// ExitFileNotFound indicates the specified file was not found.
	ExitFileNotFound = 11

	// ExitStorageError indicates a storage operation failed.
	ExitStorageError = 12

	// ExitLLMError indicates an LLM provider error.
	ExitLLMError = 20

	// ExitInternalError indicates an unexpected internal error.
	ExitInternalError = 99
)

// AgentError represents an error from the agents package with an associated exit code.
type AgentError struct {
	Code    int
	Message string
	Err     error
}

func (e *AgentError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AgentError) Unwrap() error {
	return e.Err
}

// ExitCode returns the exit code associated with this error.
func (e *AgentError) ExitCode() int {
	return e.Code
}

// NewError creates a new AgentError with the given code and message.
func NewError(code int, message string) *AgentError {
	return &AgentError{Code: code, Message: message}
}

// WrapError wraps an existing error with an AgentError.
func WrapError(code int, message string, err error) *AgentError {
	return &AgentError{Code: code, Message: message, Err: err}
}

// Predefined errors for common scenarios.
var (
	// ErrDocumentNotFound is returned when a document cannot be found.
	ErrDocumentNotFound = NewError(ExitFileNotFound, "document not found")

	// ErrConfigNotFound is returned when a style configuration cannot be found.
	ErrConfigNotFound = NewError(ExitConfigError, "style configuration not found")

	// ErrRuleNotFound is returned when a style rule cannot be found.
	ErrRuleNotFound = NewError(ExitConfigError, "style rule not found")

	// ErrInvalidConfig is returned when a style configuration is invalid.
	ErrInvalidConfig = NewError(ExitConfigError, "invalid style configuration")

	// ErrArtifactNotFound is returned when a research artifact cannot be found.
	ErrArtifactNotFound = NewError(ExitFileNotFound, "research artifact not found")

	// ErrLinkNotFound is returned when a document link cannot be found.
	ErrLinkNotFound = NewError(ExitFileNotFound, "document link not found")

	// ErrStorageFailed is returned when a storage operation fails.
	ErrStorageFailed = NewError(ExitStorageError, "storage operation failed")

	// ErrLLMUnavailable is returned when the LLM provider is unavailable.
	ErrLLMUnavailable = NewError(ExitLLMError, "LLM provider unavailable")

	// ErrLLMRateLimited is returned when the LLM provider rate limits the request.
	ErrLLMRateLimited = NewError(ExitLLMError, "LLM rate limit exceeded")

	// ErrLLMTimeout is returned when an LLM request times out.
	ErrLLMTimeout = NewError(ExitLLMError, "LLM request timed out")
)

// IsValidationError returns true if the error indicates validation failures.
func IsValidationError(err error) bool {
	var agentErr *AgentError
	if errors.As(err, &agentErr) {
		return agentErr.Code == ExitValidationError
	}
	return false
}

// IsConsistencyError returns true if the error indicates consistency issues.
func IsConsistencyError(err error) bool {
	var agentErr *AgentError
	if errors.As(err, &agentErr) {
		return agentErr.Code == ExitConsistencyError
	}
	return false
}

// IsDriftError returns true if the error indicates drift was detected.
func IsDriftError(err error) bool {
	var agentErr *AgentError
	if errors.As(err, &agentErr) {
		return agentErr.Code == ExitDriftDetected
	}
	return false
}

// IsCoverageError returns true if the error indicates coverage is below threshold.
func IsCoverageError(err error) bool {
	var agentErr *AgentError
	if errors.As(err, &agentErr) {
		return agentErr.Code == ExitCoverageBelowThreshold
	}
	return false
}

// IsConfigError returns true if the error is configuration-related.
func IsConfigError(err error) bool {
	var agentErr *AgentError
	if errors.As(err, &agentErr) {
		return agentErr.Code == ExitConfigError
	}
	return false
}

// IsLLMError returns true if the error is LLM-related.
func IsLLMError(err error) bool {
	var agentErr *AgentError
	if errors.As(err, &agentErr) {
		return agentErr.Code == ExitLLMError
	}
	return false
}

// GetExitCode extracts the exit code from an error, returning ExitInternalError for unknown errors.
func GetExitCode(err error) int {
	if err == nil {
		return ExitSuccess
	}
	var agentErr *AgentError
	if errors.As(err, &agentErr) {
		return agentErr.Code
	}
	return ExitInternalError
}
