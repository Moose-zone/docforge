package research

import (
	"errors"
	"fmt"
)

// Exit codes matching CLI conventions.
const (
	ExitSuccess         = 0
	ExitGeneralError    = 1
	ExitNotInitialized  = 2
	ExitNotFound        = 3
	ExitValidationError = 4
	ExitConflict        = 5
	ExitIOError         = 6
)

// Error types for the research library.
var (
	// ErrNotInitialized is returned when the library is not initialized.
	ErrNotInitialized = errors.New("research library not initialized")

	// ErrArtifactNotFound is returned when an artifact is not found.
	ErrArtifactNotFound = errors.New("artifact not found")

	// ErrVersionNotFound is returned when a version is not found.
	ErrVersionNotFound = errors.New("version not found")

	// ErrLinkNotFound is returned when a link is not found.
	ErrLinkNotFound = errors.New("link not found")

	// ErrValidation is returned when validation fails.
	ErrValidation = errors.New("validation error")

	// ErrConflict is returned when there's a conflict (e.g., during import).
	ErrConflict = errors.New("conflict error")
)

// ResearchError wraps an error with additional context.
type ResearchError struct {
	Op       string // Operation that failed
	Resource string // Resource involved (artifact ID, etc.)
	Err      error  // Underlying error
	ExitCode int    // Suggested exit code
}

// Error implements the error interface.
func (e *ResearchError) Error() string {
	if e.Resource != "" {
		return fmt.Sprintf("%s %s: %v", e.Op, e.Resource, e.Err)
	}
	return fmt.Sprintf("%s: %v", e.Op, e.Err)
}

// Unwrap returns the underlying error.
func (e *ResearchError) Unwrap() error {
	return e.Err
}

// NewNotFoundError creates a not found error.
func NewNotFoundError(op, resource string) *ResearchError {
	return &ResearchError{
		Op:       op,
		Resource: resource,
		Err:      ErrArtifactNotFound,
		ExitCode: ExitNotFound,
	}
}

// NewValidationError creates a validation error.
func NewValidationError(op string, err error) *ResearchError {
	return &ResearchError{
		Op:       op,
		Err:      fmt.Errorf("%w: %v", ErrValidation, err),
		ExitCode: ExitValidationError,
	}
}

// NewConflictError creates a conflict error.
func NewConflictError(op, resource string) *ResearchError {
	return &ResearchError{
		Op:       op,
		Resource: resource,
		Err:      ErrConflict,
		ExitCode: ExitConflict,
	}
}

// IsNotFound checks if an error is a not found error.
func IsNotFound(err error) bool {
	return errors.Is(err, ErrArtifactNotFound) ||
		errors.Is(err, ErrVersionNotFound) ||
		errors.Is(err, ErrLinkNotFound)
}

// IsValidation checks if an error is a validation error.
func IsValidation(err error) bool {
	return errors.Is(err, ErrValidation)
}

// GetExitCode returns the appropriate exit code for an error.
func GetExitCode(err error) int {
	if err == nil {
		return ExitSuccess
	}

	var resErr *ResearchError
	if errors.As(err, &resErr) {
		return resErr.ExitCode
	}

	if errors.Is(err, ErrNotInitialized) {
		return ExitNotInitialized
	}
	if IsNotFound(err) {
		return ExitNotFound
	}
	if IsValidation(err) {
		return ExitValidationError
	}
	if errors.Is(err, ErrConflict) {
		return ExitConflict
	}

	return ExitGeneralError
}
