// Package agents provides the public SDK for document monitoring agents.
//
// The agents package offers programmatic access to document style validation,
// research consistency checking, drift detection, and coverage reporting.
//
// Basic usage:
//
//	client, err := agents.NewClient(
//	    agents.WithBaseDir("."),
//	    agents.WithStyleConfig("style-abc12345"),
//	)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	defer client.Close()
//
//	// Validate a document against style rules
//	result, err := client.ValidateDocument(ctx, "docs/design.md", nil)
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	for _, v := range result.Violations {
//	    fmt.Printf("%s:%d: %s\n", v.DocumentPath, v.Line, v.Message)
//	}
package agents

import (
	"context"
	"fmt"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/storage"
)

// Client provides access to document monitoring agent functionality.
type Client interface {
	// Style validation (User Story 1)

	// ValidateDocument validates a document against style rules.
	ValidateDocument(ctx context.Context, documentPath string, opts *ValidateOptions) (*models.ValidateResult, error)

	// AutoFixDocument applies automatic fixes for style violations.
	AutoFixDocument(ctx context.Context, documentPath string, opts *AutoFixOptions) (*AutoFixResult, error)

	// Consistency checking (User Story 2)

	// CheckConsistency checks document consistency against linked research.
	CheckConsistency(ctx context.Context, documentPath string, opts *ConsistencyOptions) (*models.ConsistencyReport, error)

	// Drift detection (User Story 3)

	// DetectDrift scans for drift between artifacts and documents.
	DetectDrift(ctx context.Context, opts *DriftOptions) ([]models.DriftRecord, error)

	// AcknowledgeDrift marks a drift record as acknowledged.
	AcknowledgeDrift(ctx context.Context, linkID string, acknowledgedBy string) error

	// GetDriftStatus returns the current drift status.
	GetDriftStatus(ctx context.Context) (*DriftStatus, error)

	// Coverage reporting (User Story 4)

	// GetCoverageReport generates a coverage report for a document.
	GetCoverageReport(ctx context.Context, documentPath string, opts *CoverageOptions) (*models.CoverageReport, error)

	// Style configuration (User Story 5)

	// GetStyleConfig retrieves a style configuration.
	GetStyleConfig(ctx context.Context, id string) (*models.StyleConfiguration, error)

	// SaveStyleConfig saves a style configuration.
	SaveStyleConfig(ctx context.Context, config *models.StyleConfiguration) error

	// ListStyleConfigs lists all style configurations.
	ListStyleConfigs(ctx context.Context) ([]string, error)

	// Close releases resources held by the client.
	Close() error
}

// ValidateOptions configures document validation.
type ValidateOptions struct {
	// ConfigID is the style configuration ID to use.
	// If empty, uses the default configuration.
	ConfigID string

	// RuleIDs filters validation to specific rules.
	// If empty, all enabled rules are applied.
	RuleIDs []string

	// Severity filters violations by minimum severity.
	// If empty, all severities are included.
	Severity models.Severity
}

// AutoFixOptions configures automatic fix behavior.
type AutoFixOptions struct {
	// ConfigID is the style configuration ID to use.
	ConfigID string

	// RuleIDs filters fixes to specific rules.
	RuleIDs []string

	// DryRun performs a dry run without modifying files.
	DryRun bool
}

// AutoFixResult contains the result of automatic fixes.
type AutoFixResult struct {
	// DocumentPath is the path to the document.
	DocumentPath string

	// FixedCount is the number of violations fixed.
	FixedCount int

	// SkippedCount is the number of violations that couldn't be fixed.
	SkippedCount int

	// Violations contains the remaining violations after fixes.
	Violations []models.StyleViolation
}

// ConsistencyOptions configures consistency checking.
type ConsistencyOptions struct {
	// Sections filters checking to specific sections.
	// If empty, all sections are checked.
	Sections []string

	// LLMProvider specifies which LLM provider to use.
	// If empty, uses the default provider.
	LLMProvider string

	// Model specifies which model to use.
	// If empty, uses the provider's default model.
	Model string
}

// DriftOptions configures drift detection.
type DriftOptions struct {
	// DocumentPath filters drift to a specific document.
	DocumentPath string

	// ArtifactID filters drift to a specific artifact.
	ArtifactID string

	// IncludeAcknowledged includes acknowledged drift records.
	IncludeAcknowledged bool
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

// CoverageOptions configures coverage reporting.
type CoverageOptions struct {
	// Threshold sets the minimum coverage percentage.
	Threshold *float64

	// IncludeInherited includes inherited coverage in calculations.
	IncludeInherited bool
}

// ClientOption configures the client.
type ClientOption func(*clientConfig)

type clientConfig struct {
	baseDir       string
	styleConfigID string
	llmProvider   string
	llmModel      string
}

// WithBaseDir sets the base directory for storage.
func WithBaseDir(dir string) ClientOption {
	return func(c *clientConfig) {
		c.baseDir = dir
	}
}

// WithStyleConfig sets the default style configuration.
func WithStyleConfig(id string) ClientOption {
	return func(c *clientConfig) {
		c.styleConfigID = id
	}
}

// WithLLMProvider sets the LLM provider for consistency checking.
func WithLLMProvider(provider string) ClientOption {
	return func(c *clientConfig) {
		c.llmProvider = provider
	}
}

// WithLLMModel sets the LLM model for consistency checking.
func WithLLMModel(model string) ClientOption {
	return func(c *clientConfig) {
		c.llmModel = model
	}
}

// client implements the Client interface.
type client struct {
	config      *clientConfig
	paths       *storage.Paths
	styleStore  *storage.FileStyleConfigStore
	driftStore  *storage.FileDriftStore
	reportStore *storage.FileReportStore
}

// NewClient creates a new document agents client.
func NewClient(opts ...ClientOption) (Client, error) {
	cfg := &clientConfig{
		baseDir: ".",
	}

	for _, opt := range opts {
		opt(cfg)
	}

	paths := storage.NewPaths(cfg.baseDir)

	// Ensure directories exist
	if err := paths.EnsureDirectories(); err != nil {
		return nil, fmt.Errorf("failed to initialize storage: %w", err)
	}

	return &client{
		config:      cfg,
		paths:       paths,
		styleStore:  storage.NewFileStyleConfigStore(cfg.baseDir),
		driftStore:  storage.NewFileDriftStore(cfg.baseDir),
		reportStore: storage.NewFileReportStore(cfg.baseDir),
	}, nil
}

// AcknowledgeDrift marks a drift record as acknowledged.
func (c *client) AcknowledgeDrift(ctx context.Context, linkID string, acknowledgedBy string) error {
	return c.driftStore.AcknowledgeDriftRecord(ctx, linkID, acknowledgedBy)
}

// GetDriftStatus returns the current drift status.
func (c *client) GetDriftStatus(ctx context.Context) (*DriftStatus, error) {
	records, err := c.driftStore.GetDriftRecords(ctx)
	if err != nil {
		return nil, err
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

// GetStyleConfig retrieves a style configuration.
func (c *client) GetStyleConfig(ctx context.Context, id string) (*models.StyleConfiguration, error) {
	if id == "" || id == "default" {
		return c.styleStore.GetDefaultStyleConfig(ctx)
	}
	return c.styleStore.GetStyleConfig(ctx, id)
}

// SaveStyleConfig saves a style configuration.
func (c *client) SaveStyleConfig(ctx context.Context, config *models.StyleConfiguration) error {
	return c.styleStore.SaveStyleConfig(ctx, config)
}

// ListStyleConfigs lists all style configurations.
func (c *client) ListStyleConfigs(ctx context.Context) ([]string, error) {
	return c.styleStore.ListStyleConfigs(ctx)
}

// Close releases resources held by the client.
func (c *client) Close() error {
	return nil
}
