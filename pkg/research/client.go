package research

import (
	"context"
	"log/slog"

	"github.com/docforge/research/src/observability"
	"github.com/docforge/research/src/storage"
)

// Client provides the SDK interface for the research library.
type Client struct {
	paths   *storage.Paths
	logger  *observability.Logger
	tracer  *observability.TracerProvider
	metrics *observability.MetricsProvider
	config  *Config
}

// Config holds configuration options for the client.
type Config struct {
	// BaseDir is the directory where .docforge will be created.
	// Defaults to current working directory.
	BaseDir string

	// LogLevel sets the logging verbosity.
	LogLevel slog.Level

	// JSONLogs enables JSON-formatted logging.
	JSONLogs bool

	// EnableTracing enables OpenTelemetry tracing.
	EnableTracing bool

	// EnableMetrics enables OpenTelemetry metrics.
	EnableMetrics bool
}

// DefaultConfig returns the default client configuration.
func DefaultConfig() *Config {
	return &Config{
		BaseDir:       ".",
		LogLevel:      slog.LevelInfo,
		JSONLogs:      false,
		EnableTracing: false,
		EnableMetrics: false,
	}
}

// Option is a function that modifies client configuration.
type Option func(*Config)

// WithBaseDir sets the base directory for storage.
func WithBaseDir(dir string) Option {
	return func(c *Config) {
		c.BaseDir = dir
	}
}

// WithLogLevel sets the logging level.
func WithLogLevel(level slog.Level) Option {
	return func(c *Config) {
		c.LogLevel = level
	}
}

// WithJSONLogs enables JSON-formatted logging.
func WithJSONLogs(enabled bool) Option {
	return func(c *Config) {
		c.JSONLogs = enabled
	}
}

// WithTracing enables OpenTelemetry tracing.
func WithTracing(enabled bool) Option {
	return func(c *Config) {
		c.EnableTracing = enabled
	}
}

// WithMetrics enables OpenTelemetry metrics.
func WithMetrics(enabled bool) Option {
	return func(c *Config) {
		c.EnableMetrics = enabled
	}
}

// NewClient creates a new research library client.
func NewClient(ctx context.Context, opts ...Option) (*Client, error) {
	config := DefaultConfig()
	for _, opt := range opts {
		opt(config)
	}

	logger := observability.NewLogger(config.LogLevel, config.JSONLogs)

	tracer, err := observability.NewTracerProvider(ctx, config.EnableTracing)
	if err != nil {
		return nil, err
	}

	metrics, err := observability.NewMetricsProvider(ctx, config.EnableMetrics)
	if err != nil {
		return nil, err
	}

	paths := storage.NewPaths(config.BaseDir)

	client := &Client{
		paths:   paths,
		logger:  logger,
		tracer:  tracer,
		metrics: metrics,
		config:  config,
	}

	return client, nil
}

// Initialize sets up the storage directory structure.
func (c *Client) Initialize(ctx context.Context) error {
	c.logger.InfoContext(ctx, "initializing research library storage")
	return c.paths.EnsureDirectories()
}

// Close releases resources held by the client.
func (c *Client) Close(ctx context.Context) error {
	if err := c.tracer.Shutdown(ctx); err != nil {
		c.logger.ErrorContext(ctx, "failed to shutdown tracer", "error", err)
	}
	if err := c.metrics.Shutdown(ctx); err != nil {
		c.logger.ErrorContext(ctx, "failed to shutdown metrics", "error", err)
	}
	return nil
}

// IsInitialized checks if the storage has been initialized.
func (c *Client) IsInitialized() bool {
	return c.paths.Exists()
}
