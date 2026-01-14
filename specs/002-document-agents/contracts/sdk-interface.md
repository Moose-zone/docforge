# SDK Interface Contract: Document Monitoring Agents

**Feature**: 002-document-agents
**Date**: 2026-01-11
**Package**: `github.com/docforge/agents`

## Package Overview

```go
import "github.com/docforge/agents"
```

The agents package provides programmatic access to document monitoring capabilities.

## Client Interface

### Creating a Client

```go
// NewClient creates a new document agents client
func NewClient(opts ClientOptions) (*Client, error)

type ClientOptions struct {
    // StoragePath is the path to the .docforge directory
    StoragePath string

    // ResearchClient is the research library client (required)
    ResearchClient *research.Client

    // LLMProvider configures the LLM for consistency checking
    LLMProvider LLMProviderConfig

    // StyleConfigPath overrides the default style configuration
    StyleConfigPath string
}

type LLMProviderConfig struct {
    // Provider name: "anthropic", "openai", "local"
    Provider string

    // APIKey for the provider (can also use env var)
    APIKey string

    // Model to use (provider-specific)
    Model string

    // BaseURL for custom endpoints (optional)
    BaseURL string

    // Timeout for API calls
    Timeout time.Duration

    // MaxRetries for failed calls
    MaxRetries int
}
```

**Example**:
```go
researchClient, _ := research.NewClient(research.ClientOptions{
    StoragePath: ".docforge",
})

client, err := agents.NewClient(agents.ClientOptions{
    StoragePath:    ".docforge",
    ResearchClient: researchClient,
    LLMProvider: agents.LLMProviderConfig{
        Provider: "anthropic",
        APIKey:   os.Getenv("ANTHROPIC_API_KEY"),
        Model:    "claude-3-5-sonnet-20241022",
    },
})
if err != nil {
    log.Fatal(err)
}
```

## Style Validation API

### ValidateDocument

```go
// ValidateDocument validates a document against style rules
func (c *Client) ValidateDocument(ctx context.Context, req ValidateRequest) (*ValidateResult, error)

type ValidateRequest struct {
    // DocumentPath is the path to the markdown document
    DocumentPath string

    // ConfigPath overrides the default style configuration
    ConfigPath string

    // Rules filters to specific rule IDs (empty = all rules)
    Rules []string

    // MinSeverity filters results by minimum severity
    MinSeverity Severity

    // AutoFix attempts to fix violations where possible
    AutoFix bool
}

type ValidateResult struct {
    // Document path that was validated
    DocumentPath string

    // Violations found during validation
    Violations []StyleViolation

    // FixedCount is the number of auto-fixed violations (if AutoFix was true)
    FixedCount int

    // Summary counts by severity
    Summary ViolationSummary
}

type ViolationSummary struct {
    Errors   int
    Warnings int
    Info     int
}
```

**Example**:
```go
result, err := client.ValidateDocument(ctx, agents.ValidateRequest{
    DocumentPath: "docs/design.md",
    MinSeverity:  agents.SeverityWarning,
})
if err != nil {
    log.Fatal(err)
}

for _, v := range result.Violations {
    fmt.Printf("%s:%d %s [%s] %s\n",
        v.DocumentPath, v.Line, v.Severity, v.RuleID, v.Message)
    if v.Suggestion != "" {
        fmt.Printf("  Suggestion: %s\n", v.Suggestion)
    }
}
```

### AutoFixDocument

```go
// AutoFixDocument fixes auto-correctable violations in a document
func (c *Client) AutoFixDocument(ctx context.Context, req AutoFixRequest) (*AutoFixResult, error)

type AutoFixRequest struct {
    DocumentPath string
    ConfigPath   string
    Rules        []string  // Empty = all auto-fixable rules
    DryRun       bool      // Preview changes without writing
}

type AutoFixResult struct {
    DocumentPath string
    Fixed        []FixedViolation
    Skipped      []StyleViolation  // Non-auto-fixable violations
    DryRun       bool
}

type FixedViolation struct {
    Violation   StyleViolation
    OldContent  string
    NewContent  string
}
```

## Research Consistency API

### CheckConsistency

```go
// CheckConsistency analyzes document sections against linked research
func (c *Client) CheckConsistency(ctx context.Context, req ConsistencyRequest) (*ConsistencyReport, error)

type ConsistencyRequest struct {
    // DocumentPath is the path to the markdown document
    DocumentPath string

    // Sections filters to specific section refs (empty = all sections)
    Sections []string

    // Threshold is the minimum acceptable consistency score
    Threshold float64

    // IncludeUncovered includes sections with no linked research
    IncludeUncovered bool
}
```

**Example**:
```go
report, err := client.CheckConsistency(ctx, agents.ConsistencyRequest{
    DocumentPath:     "docs/design.md",
    Threshold:        0.7,
    IncludeUncovered: true,
})
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Overall consistency: %.0f%%\n", report.OverallScore*100)
for _, section := range report.Sections {
    fmt.Printf("  %s: %s (%.0f%%)\n",
        section.SectionRef, section.Status, section.ConsistencyScore*100)
    for _, issue := range section.Issues {
        fmt.Printf("    - %s: %s\n", issue.Type, issue.Explanation)
    }
}
```

## Drift Detection API

### GetDriftStatus

```go
// GetDriftStatus returns current drift records
func (c *Client) GetDriftStatus(ctx context.Context, req DriftStatusRequest) (*DriftStatusResult, error)

type DriftStatusRequest struct {
    // DocumentPath filters to a specific document (optional)
    DocumentPath string

    // ArtifactID filters to a specific artifact (optional)
    ArtifactID string

    // UnacknowledgedOnly filters to unacknowledged drift
    UnacknowledgedOnly bool

    // MaxAge filters to drift detected within duration
    MaxAge time.Duration
}

type DriftStatusResult struct {
    Records              []DriftRecord
    UnacknowledgedCount  int
    AcknowledgedCount    int
}
```

### AcknowledgeDrift

```go
// AcknowledgeDrift marks a drift record as acknowledged
func (c *Client) AcknowledgeDrift(ctx context.Context, req AcknowledgeRequest) error

type AcknowledgeRequest struct {
    // LinkID is the specific link to acknowledge
    LinkID string

    // DocumentPath acknowledges all drift for a document (alternative to LinkID)
    DocumentPath string

    // AcknowledgedBy is the user/system acknowledging
    AcknowledgedBy string
}
```

**Example**:
```go
status, err := client.GetDriftStatus(ctx, agents.DriftStatusRequest{
    UnacknowledgedOnly: true,
})
if err != nil {
    log.Fatal(err)
}

for _, record := range status.Records {
    fmt.Printf("Drift: %s %s (artifact %s v%d)\n",
        record.DocumentPath, record.SectionRef,
        record.ArtifactID, record.ArtifactVersion)
}

// Acknowledge specific drift
err = client.AcknowledgeDrift(ctx, agents.AcknowledgeRequest{
    LinkID:         "lnk-a1b2c3d4",
    AcknowledgedBy: "user@example.com",
})
```

## Coverage Reporting API

### GetCoverageReport

```go
// GetCoverageReport generates a research coverage report
func (c *Client) GetCoverageReport(ctx context.Context, req CoverageRequest) (*CoverageReport, error)

type CoverageRequest struct {
    // DocumentPath is the path to the markdown document
    DocumentPath string

    // Threshold is the minimum acceptable coverage percentage
    Threshold float64

    // MaxDepth limits analysis to heading depth (1-6, 0 = all)
    MaxDepth int

    // IncludeArtifactDetails includes linked artifact info
    IncludeArtifactDetails bool
}
```

**Example**:
```go
report, err := client.GetCoverageReport(ctx, agents.CoverageRequest{
    DocumentPath: "docs/design.md",
    Threshold:    80.0,
    MaxDepth:     3,
})
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Coverage: %.0f%% (%d/%d sections)\n",
    report.CoveragePercentage, report.CoveredSections, report.TotalSections)

if !report.ThresholdMet {
    fmt.Println("Uncovered sections:")
    for _, section := range report.UncoveredSections {
        fmt.Printf("  - %s\n", section)
    }
}
```

## Style Configuration API

### LoadStyleConfig

```go
// LoadStyleConfig loads a style configuration
func (c *Client) LoadStyleConfig(ctx context.Context, path string) (*StyleConfiguration, error)
```

### SaveStyleConfig

```go
// SaveStyleConfig saves a style configuration
func (c *Client) SaveStyleConfig(ctx context.Context, config *StyleConfiguration) error
```

### GetDefaultConfig

```go
// GetDefaultConfig returns the default style configuration
func (c *Client) GetDefaultConfig() *StyleConfiguration
```

**Example**:
```go
// Load existing config
config, err := client.LoadStyleConfig(ctx, ".docforge/style/configs/team.yaml")
if err != nil {
    // Use default if not found
    config = client.GetDefaultConfig()
}

// Modify rules
for i, rule := range config.Rules {
    if rule.ID == "max-line-length" {
        config.Rules[i].Options["limit"] = 100
    }
}

// Save modified config
config.Name = "team-modified"
err = client.SaveStyleConfig(ctx, config)
```

## Error Types

```go
var (
    // ErrDocumentNotFound is returned when the document doesn't exist
    ErrDocumentNotFound = errors.New("document not found")

    // ErrParseError is returned when markdown parsing fails
    ErrParseError = errors.New("failed to parse document")

    // ErrConfigNotFound is returned when style config doesn't exist
    ErrConfigNotFound = errors.New("style configuration not found")

    // ErrNoLinkedResearch is returned when no research links exist
    ErrNoLinkedResearch = errors.New("no linked research artifacts")

    // ErrLLMProviderError is returned on LLM API failures
    ErrLLMProviderError = errors.New("LLM provider error")

    // ErrThresholdNotMet is returned when threshold check fails
    ErrThresholdNotMet = errors.New("threshold not met")
)
```

## Context and Cancellation

All methods accept a `context.Context` for cancellation and timeouts:

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

report, err := client.CheckConsistency(ctx, req)
if errors.Is(err, context.DeadlineExceeded) {
    log.Println("Consistency check timed out")
}
```

## Thread Safety

The `Client` is safe for concurrent use. Multiple goroutines can call methods simultaneously.

```go
var wg sync.WaitGroup
docs := []string{"doc1.md", "doc2.md", "doc3.md"}

for _, doc := range docs {
    wg.Add(1)
    go func(path string) {
        defer wg.Done()
        result, _ := client.ValidateDocument(ctx, agents.ValidateRequest{
            DocumentPath: path,
        })
        fmt.Printf("%s: %d violations\n", path, len(result.Violations))
    }(doc)
}
wg.Wait()
```
