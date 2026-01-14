# SDK Interface Contract: Artifact Quality Score

**Feature**: 003-artifact-quality-score
**Date**: 2026-01-13
**Package**: `github.com/docforge/research/pkg/agents`

## Package Overview

```go
import "github.com/docforge/research/pkg/agents"
```

The quality score API extends the existing agents package with methods for quality assessment.

## Client Interface Extension

### Quality Score Methods

```go
// Client interface extension for quality scoring
type Client interface {
    // Existing methods...

    // Quality Score Methods (User Story 1, 2)

    // SetQualityScore assigns or updates the quality score for an artifact.
    SetQualityScore(ctx context.Context, req SetQualityScoreRequest) (*QualityScoreResult, error)

    // GetQualityScore retrieves the current quality score for an artifact.
    GetQualityScore(ctx context.Context, artifactID string) (*QualityScore, error)

    // Quality History Methods (User Story 3)

    // GetQualityHistory retrieves the complete quality score history for an artifact.
    GetQualityHistory(ctx context.Context, artifactID string) (*QualityHistory, error)

    // Search Extension (User Story 4)

    // SearchArtifacts is extended to support quality score filtering.
    // Use QualityFilter in SearchRequest.
}
```

## Request/Response Types

### SetQualityScoreRequest

```go
// SetQualityScoreRequest contains parameters for setting a quality score.
type SetQualityScoreRequest struct {
    // ArtifactID is the target artifact (required).
    ArtifactID string

    // Score is the quality value between 0.0 and 1.0 (required).
    Score float64

    // Reason explains why this score was assigned (optional but recommended).
    Reason string

    // Assessor identifies who made this assessment (optional, defaults to "anonymous").
    Assessor string
}
```

### QualityScoreResult

```go
// QualityScoreResult is returned after setting a quality score.
type QualityScoreResult struct {
    // ArtifactID is the artifact that was scored.
    ArtifactID string

    // Score is the assigned quality score.
    Score float64

    // Assessor is who made the assessment.
    Assessor string

    // Timestamp is when the score was assigned.
    Timestamp time.Time

    // PreviousScore is the score before this update (nil if first assessment).
    PreviousScore *float64
}
```

### QualityScore

```go
// QualityScore represents the current quality assessment for an artifact.
type QualityScore struct {
    // Value is the quality score between 0.0 and 1.0.
    Value float64

    // Assessor is who assigned this score.
    Assessor string

    // Timestamp is when the score was assigned.
    Timestamp time.Time
}
```

### QualityHistory

```go
// QualityHistory contains the complete history of quality score changes.
type QualityHistory struct {
    // ArtifactID is the artifact this history belongs to.
    ArtifactID string

    // CurrentScore is the current quality score (nil if never assessed).
    CurrentScore *QualityScore

    // Entries is the complete list of score changes in chronological order.
    Entries []QualityHistoryEntry
}

// QualityHistoryEntry represents a single quality score change.
type QualityHistoryEntry struct {
    // PreviousScore is the score before this change (nil for first entry).
    PreviousScore *float64

    // NewScore is the score after this change.
    NewScore float64

    // Reason explains why the score was changed.
    Reason string

    // Assessor is who made this change.
    Assessor string

    // Timestamp is when the change was made.
    Timestamp time.Time
}
```

### Search Extension

```go
// QualityFilter specifies quality score filtering criteria.
type QualityFilter struct {
    // MinScore filters to artifacts with score >= this value.
    MinScore *float64

    // MaxScore filters to artifacts with score <= this value.
    MaxScore *float64

    // IncludeUnassessed includes artifacts without quality scores.
    IncludeUnassessed bool
}

// SearchRequest extension (add to existing)
type SearchRequest struct {
    // Existing fields...

    // Quality filters results by quality score.
    Quality *QualityFilter
}
```

## Usage Examples

### Setting a Quality Score

```go
client, err := agents.NewClient(agents.WithBaseDir("."))
if err != nil {
    log.Fatal(err)
}
defer client.Close()

result, err := client.SetQualityScore(ctx, agents.SetQualityScoreRequest{
    ArtifactID: "art-12345678",
    Score:      0.85,
    Reason:     "Verified against peer-reviewed source",
    Assessor:   "researcher@lab.edu",
})
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Score set: %.4f (previous: %v)\n", result.Score, result.PreviousScore)
```

### Getting Current Quality Score

```go
score, err := client.GetQualityScore(ctx, "art-12345678")
if err != nil {
    if errors.Is(err, agents.ErrQualityNotAssessed) {
        fmt.Println("Artifact has no quality score")
        return
    }
    log.Fatal(err)
}

fmt.Printf("Quality: %.4f by %s at %s\n",
    score.Value, score.Assessor, score.Timestamp.Format(time.RFC3339))
```

### Viewing Quality History

```go
history, err := client.GetQualityHistory(ctx, "art-12345678")
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Current score: %.4f\n", history.CurrentScore.Value)
fmt.Printf("History (%d entries):\n", len(history.Entries))
for i, entry := range history.Entries {
    fmt.Printf("  [%d] %.4f → %.4f by %s: %s\n",
        i+1,
        entry.PreviousScore,
        entry.NewScore,
        entry.Assessor,
        entry.Reason)
}
```

### Searching by Quality Score

```go
minScore := 0.8
results, err := client.SearchArtifacts(ctx, agents.SearchRequest{
    Query: "machine learning",
    Quality: &agents.QualityFilter{
        MinScore: &minScore,
    },
})
if err != nil {
    log.Fatal(err)
}

for _, artifact := range results.Artifacts {
    fmt.Printf("%s: %s (quality: %.2f)\n",
        artifact.ID, artifact.Title, artifact.QualityScore)
}
```

## Error Types

```go
var (
    // ErrInvalidScore is returned when score is outside 0.0-1.0 range.
    ErrInvalidScore = errors.New("score must be between 0.0 and 1.0")

    // ErrQualityNotAssessed is returned when artifact has no quality score.
    ErrQualityNotAssessed = errors.New("artifact has no quality score assigned")

    // ErrArtifactNotFound is returned when the artifact doesn't exist.
    ErrArtifactNotFound = errors.New("artifact not found")
)
```

## Thread Safety

All quality score methods are thread-safe. Concurrent calls to `SetQualityScore` for the same artifact follow last-write-wins semantics, with all updates preserved in history.

```go
var wg sync.WaitGroup
artifacts := []string{"art-11111111", "art-22222222", "art-33333333"}

for _, id := range artifacts {
    wg.Add(1)
    go func(artifactID string) {
        defer wg.Done()
        _, err := client.SetQualityScore(ctx, agents.SetQualityScoreRequest{
            ArtifactID: artifactID,
            Score:      0.75,
            Assessor:   "batch-process",
        })
        if err != nil {
            log.Printf("Failed to score %s: %v", artifactID, err)
        }
    }(id)
}
wg.Wait()
```

## Context and Cancellation

All methods accept a `context.Context` for cancellation and timeouts:

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

score, err := client.GetQualityScore(ctx, "art-12345678")
if errors.Is(err, context.DeadlineExceeded) {
    log.Println("Quality score lookup timed out")
}
```
