# Quickstart: Artifact Quality Score

Get started with quality scoring for your research artifacts in under 5 minutes.

## Prerequisites

- DocForge research library initialized (`dfr init`)
- At least one research artifact created

## Basic Usage

### 1. Assign a Quality Score

Score an artifact based on your assessment of its truthfulness:

```bash
# Assign a quality score (0.0 = verified false, 1.0 = apodictically certain)
dfr quality set art-12345678 0.85 --reason "Verified against primary source"
```

**Output:**
```
Quality score updated for art-12345678

  Score:    0.85
  Assessor: anonymous
  Time:     2026-01-13 10:30:00 UTC
  Reason:   Verified against primary source
```

### 2. View Current Quality Score

Check the quality score of any artifact:

```bash
dfr quality show art-12345678
```

**Output:**
```
Quality Score: art-12345678

  Score:    0.85
  Assessor: anonymous
  Time:     2026-01-13 10:30:00 UTC

  Interpretation:
    0.85 indicates high confidence in accuracy
    (0.0 = verified false, 1.0 = apodictically certain)
```

### 3. Update a Score with Reason

When your assessment changes, update the score with an explanation:

```bash
dfr quality set art-12345678 0.65 --reason "Found methodological issues" --assessor "reviewer@lab.edu"
```

### 4. View Score History

See how an artifact's quality assessment has evolved:

```bash
dfr quality history art-12345678
```

**Output:**
```
Quality Score History: art-12345678

Current Score: 0.65

History (2 entries):

  [1] 2026-01-13 10:30:00 UTC
      Score: null → 0.85
      By:    anonymous
      Reason: Verified against primary source

  [2] 2026-01-13 14:00:00 UTC
      Score: 0.85 → 0.65
      By:    reviewer@lab.edu
      Reason: Found methodological issues
```

### 5. Find High-Quality Artifacts

Search for artifacts by quality score:

```bash
# Find artifacts with quality >= 0.8
dfr search --quality-min 0.8

# Find low-quality artifacts needing review
dfr search --quality-max 0.4

# Find artifacts in a specific range
dfr search --quality-min 0.5 --quality-max 0.7
```

## Quality Score Scale

| Score Range | Interpretation |
|-------------|----------------|
| 0.9 - 1.0 | Apodictically certain (proven, undeniable) |
| 0.7 - 0.9 | High confidence (well-verified) |
| 0.5 - 0.7 | Moderate confidence (reasonable support) |
| 0.3 - 0.5 | Low confidence (limited support) |
| 0.1 - 0.3 | Very low confidence (questionable) |
| 0.0 - 0.1 | Verified to be false or misleading |

## SDK Usage

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/docforge/research/pkg/agents"
)

func main() {
    client, err := agents.NewClient(agents.WithBaseDir("."))
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    ctx := context.Background()

    // Set quality score
    result, err := client.SetQualityScore(ctx, agents.SetQualityScoreRequest{
        ArtifactID: "art-12345678",
        Score:      0.85,
        Reason:     "Verified against primary source",
        Assessor:   "researcher@lab.edu",
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Score set: %.4f\n", result.Score)

    // Get current score
    score, err := client.GetQualityScore(ctx, "art-12345678")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Current score: %.4f by %s\n", score.Value, score.Assessor)

    // View history
    history, err := client.GetQualityHistory(ctx, "art-12345678")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("History entries: %d\n", len(history.Entries))
}
```

## Integration with Reports

Quality scores automatically appear in coverage and consistency reports:

```bash
# Coverage report includes quality scores
dfr coverage docs/design.md
```

**Output:**
```
Coverage Report: docs/design.md

Coverage: 75% (6/8 sections)

Covered Sections:
  ✓ ## Overview (2 artifacts)
      art-12345678 "ML Benchmarks" (quality: 0.85)
      art-87654321 "Performance Study" (quality: 0.72)
  ✓ ## Architecture (1 artifact)
      art-abcdef01 "System Design" (quality: not assessed)
```

## Best Practices

1. **Always provide a reason**: Helps track why scores change over time
2. **Re-assess after new evidence**: Update scores when you learn new information
3. **Use the full range**: 0.0 and 1.0 are valid for truly false or certain information
4. **Include assessor identity**: Track who made each assessment for accountability
5. **Review low-score artifacts**: Regularly check artifacts with scores below 0.5

## Next Steps

- Run `dfr quality --help` for full command reference
- See [CLI Interface](contracts/cli-interface.md) for detailed command specifications
- See [SDK Interface](contracts/sdk-interface.md) for programmatic API documentation
