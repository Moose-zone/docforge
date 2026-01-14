package observability

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/stdout/stdoutmetric"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
)

// MetricsProvider wraps the OpenTelemetry metrics provider.
type MetricsProvider struct {
	provider *sdkmetric.MeterProvider
}

// NewMetricsProvider creates a new metrics provider with stdout exporter.
// For production use, replace with OTLP exporter.
func NewMetricsProvider(ctx context.Context, enabled bool) (*MetricsProvider, error) {
	if !enabled {
		// Return a no-op provider when metrics are disabled
		return &MetricsProvider{}, nil
	}

	exporter, err := stdoutmetric.New()
	if err != nil {
		return nil, err
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(ServiceName),
		),
	)
	if err != nil {
		return nil, err
	}

	provider := sdkmetric.NewMeterProvider(
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(exporter)),
		sdkmetric.WithResource(res),
	)

	otel.SetMeterProvider(provider)

	return &MetricsProvider{provider: provider}, nil
}

// Meter returns a meter for the given name.
func (mp *MetricsProvider) Meter(name string) metric.Meter {
	if mp.provider == nil {
		return otel.Meter(name)
	}
	return mp.provider.Meter(name)
}

// Shutdown gracefully shuts down the metrics provider.
func (mp *MetricsProvider) Shutdown(ctx context.Context) error {
	if mp.provider == nil {
		return nil
	}
	return mp.provider.Shutdown(ctx)
}

// ResearchMetrics holds the metrics instruments for the research library.
type ResearchMetrics struct {
	meter metric.Meter

	// Artifact metrics
	ArtifactsCreated metric.Int64Counter
	ArtifactsUpdated metric.Int64Counter
	ArtifactsDeleted metric.Int64Counter

	// Search metrics
	SearchQueries   metric.Int64Counter
	SearchLatency   metric.Float64Histogram
	SearchResultsCount metric.Int64Histogram

	// Version metrics
	VersionsCreated metric.Int64Counter

	// Storage metrics
	StorageOperations metric.Int64Counter
	StorageLatency    metric.Float64Histogram
}

// NewResearchMetrics creates metrics instruments for the research library.
func NewResearchMetrics(meter metric.Meter) (*ResearchMetrics, error) {
	m := &ResearchMetrics{meter: meter}

	var err error

	m.ArtifactsCreated, err = meter.Int64Counter("docforge.artifacts.created",
		metric.WithDescription("Number of artifacts created"))
	if err != nil {
		return nil, err
	}

	m.ArtifactsUpdated, err = meter.Int64Counter("docforge.artifacts.updated",
		metric.WithDescription("Number of artifacts updated"))
	if err != nil {
		return nil, err
	}

	m.ArtifactsDeleted, err = meter.Int64Counter("docforge.artifacts.deleted",
		metric.WithDescription("Number of artifacts deleted"))
	if err != nil {
		return nil, err
	}

	m.SearchQueries, err = meter.Int64Counter("docforge.search.queries",
		metric.WithDescription("Number of search queries executed"))
	if err != nil {
		return nil, err
	}

	m.SearchLatency, err = meter.Float64Histogram("docforge.search.latency",
		metric.WithDescription("Search query latency in milliseconds"),
		metric.WithUnit("ms"))
	if err != nil {
		return nil, err
	}

	m.SearchResultsCount, err = meter.Int64Histogram("docforge.search.results_count",
		metric.WithDescription("Number of results returned per search"))
	if err != nil {
		return nil, err
	}

	m.VersionsCreated, err = meter.Int64Counter("docforge.versions.created",
		metric.WithDescription("Number of artifact versions created"))
	if err != nil {
		return nil, err
	}

	m.StorageOperations, err = meter.Int64Counter("docforge.storage.operations",
		metric.WithDescription("Number of storage operations"))
	if err != nil {
		return nil, err
	}

	m.StorageLatency, err = meter.Float64Histogram("docforge.storage.latency",
		metric.WithDescription("Storage operation latency in milliseconds"),
		metric.WithUnit("ms"))
	if err != nil {
		return nil, err
	}

	return m, nil
}
