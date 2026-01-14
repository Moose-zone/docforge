# SDK Interface Contract: Research Library

**Feature**: 001-research-library
**Date**: 2026-01-08
**Language**: Go

## Package Structure

```go
package research // import "github.com/docforge/research"
```

## Core Types

```go
// Artifact represents a research artifact with full metadata
type Artifact struct {
    ID            string          `json:"id"`
    Title         string          `json:"title"`
    Content       string          `json:"content"`
    ContentStatus ContentStatus   `json:"contentStatus"`
    SourceRef     SourceReference `json:"sourceRef"`
    RetrievalDate time.Time       `json:"retrievalDate"`
    Confidence    ConfidenceLevel `json:"confidence"`
    Tags          []string        `json:"tags"`
    Version       int             `json:"version"`
    CreatedAt     time.Time       `json:"createdAt"`
    ModifiedAt    time.Time       `json:"modifiedAt"`
    DeletedAt     *time.Time      `json:"deletedAt,omitempty"`
}

// ArtifactVersion represents a historical snapshot
type ArtifactVersion struct {
    Version       int       `json:"version"`
    Content       string    `json:"content"`
    Timestamp     time.Time `json:"timestamp"`
    ChangeSummary string    `json:"changeSummary,omitempty"`
    ParentVersion *int      `json:"parentVersion,omitempty"`
}

// SourceReference describes where research originated
type SourceReference struct {
    URL          string       `json:"url,omitempty"`
    FilePath     string       `json:"filePath,omitempty"`
    SourceType   SourceType   `json:"sourceType"`
    AccessDate   time.Time    `json:"accessDate"`
    Availability Availability `json:"availability"`
}

// DocumentLink connects artifacts to document sections
type DocumentLink struct {
    ID         string    `json:"id"`
    ArtifactID string    `json:"artifactId"`
    DocumentID string    `json:"documentId"`
    SectionRef string    `json:"sectionRef"`
    LinkType   LinkType  `json:"linkType"`
    CreatedAt  time.Time `json:"createdAt"`
}

// SearchResult contains a matched artifact with relevance score
type SearchResult struct {
    Artifact *Artifact `json:"artifact"`
    Score    float64   `json:"score"`
    Matches  []Match   `json:"matches,omitempty"`
}

// Match describes where in the artifact the query matched
type Match struct {
    Field    string `json:"field"`
    Fragment string `json:"fragment"`
}
```

## Client Interface

```go
// Client provides access to the research library
type Client interface {
    // Artifact operations
    CreateArtifact(ctx context.Context, req CreateArtifactRequest) (*Artifact, error)
    GetArtifact(ctx context.Context, id string) (*Artifact, error)
    UpdateArtifact(ctx context.Context, id string, req UpdateArtifactRequest) (*Artifact, error)
    DeleteArtifact(ctx context.Context, id string) error
    RetryFetch(ctx context.Context, id string) (*Artifact, error)

    // Search operations
    Search(ctx context.Context, req SearchRequest) (*SearchResponse, error)

    // Version operations
    GetVersionHistory(ctx context.Context, id string) ([]ArtifactVersion, error)
    GetVersion(ctx context.Context, id string, version int) (*ArtifactVersion, error)
    DiffVersions(ctx context.Context, id string, v1, v2 int) (*VersionDiff, error)

    // Lineage operations
    LinkToDocument(ctx context.Context, req LinkRequest) (*DocumentLink, error)
    UnlinkFromDocument(ctx context.Context, linkID string) error
    GetArtifactLinks(ctx context.Context, artifactID string) ([]DocumentLink, error)
    GetDocumentLinks(ctx context.Context, documentID string) ([]DocumentLink, error)

    // Export/Import operations
    Export(ctx context.Context, req ExportRequest) (*ExportResult, error)
    Import(ctx context.Context, req ImportRequest) (*ImportResult, error)

    // Corpus operations
    GetCorpusInfo(ctx context.Context) (*CorpusInfo, error)
}
```

## Request/Response Types

### Artifact Operations

```go
// CreateArtifactRequest defines parameters for creating an artifact
type CreateArtifactRequest struct {
    Title      string          `json:"title"`
    Content    string          `json:"content,omitempty"`    // Optional if fetching from URL
    SourceRef  SourceReference `json:"sourceRef"`
    Confidence ConfidenceLevel `json:"confidence,omitempty"` // Defaults to "medium"
    Tags       []string        `json:"tags,omitempty"`
    FetchURL   bool            `json:"fetchUrl,omitempty"`   // Auto-fetch content from URL
}

// UpdateArtifactRequest defines parameters for updating an artifact
type UpdateArtifactRequest struct {
    Title         *string          `json:"title,omitempty"`
    Content       *string          `json:"content,omitempty"`
    Confidence    *ConfidenceLevel `json:"confidence,omitempty"`
    Tags          []string         `json:"tags,omitempty"`
    ChangeSummary string           `json:"changeSummary,omitempty"`
}
```

### Search Operations

```go
// SearchRequest defines search parameters
type SearchRequest struct {
    Query      string           `json:"query"`
    Filters    *SearchFilters   `json:"filters,omitempty"`
    Limit      int              `json:"limit,omitempty"`  // Default: 20, Max: 100
    Offset     int              `json:"offset,omitempty"`
    SortBy     string           `json:"sortBy,omitempty"` // "relevance", "date", "title"
    SortOrder  string           `json:"sortOrder,omitempty"` // "asc", "desc"
}

// SearchFilters for narrowing results
type SearchFilters struct {
    Confidence    []ConfidenceLevel `json:"confidence,omitempty"`
    SourceType    []SourceType      `json:"sourceType,omitempty"`
    Tags          []string          `json:"tags,omitempty"`
    DateFrom      *time.Time        `json:"dateFrom,omitempty"`
    DateTo        *time.Time        `json:"dateTo,omitempty"`
    ContentStatus []ContentStatus   `json:"contentStatus,omitempty"`
}

// SearchResponse contains search results
type SearchResponse struct {
    Results     []SearchResult `json:"results"`
    Total       int            `json:"total"`
    Limit       int            `json:"limit"`
    Offset      int            `json:"offset"`
    Suggestions []string       `json:"suggestions,omitempty"` // If no results
}
```

### Version Operations

```go
// VersionDiff shows differences between two versions
type VersionDiff struct {
    ArtifactID string       `json:"artifactId"`
    FromVersion int         `json:"fromVersion"`
    ToVersion   int         `json:"toVersion"`
    Additions   []DiffChunk `json:"additions"`
    Deletions   []DiffChunk `json:"deletions"`
    Changes     []DiffChunk `json:"changes"`
}

// DiffChunk represents a section of changed text
type DiffChunk struct {
    StartLine int    `json:"startLine"`
    EndLine   int    `json:"endLine"`
    Content   string `json:"content"`
}
```

### Lineage Operations

```go
// LinkRequest creates a document-artifact link
type LinkRequest struct {
    ArtifactID string   `json:"artifactId"`
    DocumentID string   `json:"documentId"`
    SectionRef string   `json:"sectionRef"`
    LinkType   LinkType `json:"linkType"`
}
```

### Export/Import Operations

```go
// ExportRequest defines what to export
type ExportRequest struct {
    ArtifactIDs    []string `json:"artifactIds,omitempty"`    // Specific IDs or empty for all
    IncludeLinks   bool     `json:"includeLinks,omitempty"`
    IncludeHistory bool     `json:"includeHistory,omitempty"`
}

// ExportResult contains the export archive
type ExportResult struct {
    Data          []byte    `json:"data"`          // JSON archive
    ArtifactCount int       `json:"artifactCount"`
    ExportedAt    time.Time `json:"exportedAt"`
}

// ImportRequest defines import parameters
type ImportRequest struct {
    Data            []byte         `json:"data"`                      // JSON archive
    ConflictPolicy  ConflictPolicy `json:"conflictPolicy,omitempty"`  // Default: "skip"
}

// ConflictPolicy determines how to handle ID conflicts
type ConflictPolicy string
const (
    ConflictPolicySkip      ConflictPolicy = "skip"      // Skip conflicting artifacts
    ConflictPolicyOverwrite ConflictPolicy = "overwrite" // Replace existing
    ConflictPolicyRename    ConflictPolicy = "rename"    // Create with new ID
)

// ImportResult summarizes the import
type ImportResult struct {
    Imported   int      `json:"imported"`
    Skipped    int      `json:"skipped"`
    Errors     []string `json:"errors,omitempty"`
    IDMappings map[string]string `json:"idMappings,omitempty"` // Old ID -> New ID for renamed
}
```

### Corpus Operations

```go
// CorpusInfo describes the research corpus
type CorpusInfo struct {
    ID            string    `json:"id"`
    Name          string    `json:"name"`
    Description   string    `json:"description,omitempty"`
    ArtifactCount int       `json:"artifactCount"`
    CreatedAt     time.Time `json:"createdAt"`
    ModifiedAt    time.Time `json:"modifiedAt"`
}
```

## Error Types

```go
// Error codes for SDK operations
var (
    ErrNotFound       = errors.New("artifact not found")
    ErrAlreadyExists  = errors.New("artifact already exists")
    ErrInvalidInput   = errors.New("invalid input")
    ErrFetchFailed    = errors.New("failed to fetch content from source")
    ErrStorageError   = errors.New("storage operation failed")
    ErrSearchError    = errors.New("search operation failed")
    ErrVersionError   = errors.New("version operation failed")
)

// APIError provides detailed error information
type APIError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Details map[string]interface{} `json:"details,omitempty"`
}
```

## Client Options

```go
// ClientOptions configures the research client
type ClientOptions struct {
    StoragePath string        // Path to .docforge directory
    Logger      *slog.Logger  // Custom logger (optional)
    Tracer      trace.Tracer  // OpenTelemetry tracer (optional)
}

// NewClient creates a new research library client
func NewClient(opts ClientOptions) (Client, error)
```

## Usage Example

```go
package main

import (
    "context"
    "log"
    "github.com/docforge/research"
)

func main() {
    // Initialize client
    client, err := research.NewClient(research.ClientOptions{
        StoragePath: ".docforge",
    })
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()

    // Create an artifact
    artifact, err := client.CreateArtifact(ctx, research.CreateArtifactRequest{
        Title: "Go Best Practices",
        SourceRef: research.SourceReference{
            URL:        "https://example.com/go-practices",
            SourceType: research.SourceTypeWeb,
        },
        FetchURL:   true,
        Confidence: research.ConfidenceHigh,
        Tags:       []string{"go", "best-practices"},
    })
    if err != nil {
        log.Fatal(err)
    }

    // Search for artifacts
    results, err := client.Search(ctx, research.SearchRequest{
        Query: "best practices",
        Filters: &research.SearchFilters{
            Confidence: []research.ConfidenceLevel{research.ConfidenceHigh},
        },
        Limit: 10,
    })
    if err != nil {
        log.Fatal(err)
    }

    // Link to a document
    _, err = client.LinkToDocument(ctx, research.LinkRequest{
        ArtifactID: artifact.ID,
        DocumentID: "doc-123",
        SectionRef: "## Technical Approach",
        LinkType:   research.LinkTypeSupports,
    })
    if err != nil {
        log.Fatal(err)
    }
}
```
