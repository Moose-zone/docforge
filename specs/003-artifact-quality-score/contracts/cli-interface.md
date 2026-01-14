# CLI Interface Contract: Artifact Quality Score

**Feature**: 003-artifact-quality-score
**Date**: 2026-01-13
**Binary**: `dfr` (extends existing research library CLI)

## Command Overview

| Command | Description | User Story |
|---------|-------------|------------|
| `dfr quality set` | Assign or update quality score | US1, US2 |
| `dfr quality show` | Display current quality score | US1 |
| `dfr quality history` | View quality score history | US3 |
| `dfr search --quality` | Filter artifacts by quality score | US4 |

## Quality Score Commands

### dfr quality set

Assign or update the quality score for an artifact.

```
dfr quality set <artifact-id> <score> [flags]

Arguments:
  artifact-id   Artifact ID (format: art-XXXXXXXX)
  score         Quality score between 0.0 and 1.0

Flags:
  --reason <text>      Reason for this assessment (recommended)
  --assessor <name>    Assessor identity (default: current user or "anonymous")
  --format <type>      Output format: text, json (default: text)

Exit Codes:
  0  Score assigned/updated successfully
  1  Invalid score value (out of range)
  2  Artifact not found
  3  Validation error
```

**Example Usage**:
```bash
# Assign initial quality score
dfr quality set art-12345678 0.85 --reason "Verified against authoritative source"

# Update existing score
dfr quality set art-12345678 0.65 --reason "Methodology issues discovered" --assessor "reviewer@lab.edu"

# Boundary values
dfr quality set art-12345678 1.0 --reason "Apodictically certain - mathematical proof"
dfr quality set art-12345678 0.0 --reason "Verified to be completely false"
```

**Example Output (text)**:
```
Quality score updated for art-12345678

  Score:    0.85
  Assessor: researcher@lab.edu
  Time:     2026-01-13 10:30:00 UTC
  Reason:   Verified against authoritative source

Previous score: 0.90 (by other@lab.edu on 2026-01-10)
```

**Example Output (json)**:
```json
{
  "artifactId": "art-12345678",
  "score": 0.85,
  "assessor": "researcher@lab.edu",
  "timestamp": "2026-01-13T10:30:00Z",
  "reason": "Verified against authoritative source",
  "previousScore": 0.90
}
```

### dfr quality show

Display the current quality score for an artifact.

```
dfr quality show <artifact-id> [flags]

Arguments:
  artifact-id   Artifact ID (format: art-XXXXXXXX)

Flags:
  --format <type>      Output format: text, json (default: text)

Exit Codes:
  0  Success
  1  Artifact has no quality score
  2  Artifact not found
```

**Example Output (text)**:
```
Quality Score: art-12345678

  Score:    0.85
  Assessor: researcher@lab.edu
  Time:     2026-01-13 10:30:00 UTC

  Interpretation:
    0.85 indicates high confidence in accuracy
    (0.0 = verified false, 1.0 = apodictically certain)
```

**Example Output (unassessed)**:
```
Quality Score: art-12345678

  Status: Not assessed

  Run 'dfr quality set art-12345678 <score>' to assign a quality score.
```

### dfr quality history

View the complete history of quality score changes.

```
dfr quality history <artifact-id> [flags]

Arguments:
  artifact-id   Artifact ID (format: art-XXXXXXXX)

Flags:
  --limit <n>          Show only last N entries (default: all)
  --format <type>      Output format: text, json (default: text)

Exit Codes:
  0  Success
  1  No quality history exists
  2  Artifact not found
```

**Example Output (text)**:
```
Quality Score History: art-12345678

Current Score: 0.65

History (2 entries):

  [1] 2026-01-13 10:30:00 UTC
      Score: null → 0.85
      By:    researcher@lab.edu
      Reason: Verified against authoritative source

  [2] 2026-01-15 14:00:00 UTC
      Score: 0.85 → 0.65
      By:    reviewer@lab.edu
      Reason: Methodology issues discovered in source study
```

**Example Output (json)**:
```json
{
  "artifactId": "art-12345678",
  "currentScore": 0.65,
  "history": [
    {
      "previousScore": null,
      "newScore": 0.85,
      "reason": "Verified against authoritative source",
      "assessor": "researcher@lab.edu",
      "timestamp": "2026-01-13T10:30:00Z"
    },
    {
      "previousScore": 0.85,
      "newScore": 0.65,
      "reason": "Methodology issues discovered in source study",
      "assessor": "reviewer@lab.edu",
      "timestamp": "2026-01-15T14:00:00Z"
    }
  ]
}
```

## Search Integration

### dfr search (extended)

Filter artifacts by quality score using the existing search command.

```
dfr search [query] [flags]

New Quality-Related Flags:
  --quality-min <score>    Minimum quality score (0.0-1.0)
  --quality-max <score>    Maximum quality score (0.0-1.0)
  --include-unassessed     Include artifacts without quality scores

Exit Codes:
  0  Success (results found or no results)
  1  Invalid query or filter values
```

**Example Usage**:
```bash
# Find high-quality artifacts
dfr search --quality-min 0.8

# Find artifacts needing review (low quality)
dfr search --quality-max 0.5

# Find artifacts in a specific range
dfr search --quality-min 0.4 --quality-max 0.7

# Include unassessed artifacts
dfr search --quality-min 0.5 --include-unassessed

# Combine with other search criteria
dfr search "machine learning" --tags research --quality-min 0.7
```

**Example Output (text)**:
```
Search Results (3 artifacts, filtered by quality >= 0.8):

  art-12345678  Machine Learning Benchmarks 2025
                Quality: 0.95 | Confidence: high | Tags: research, ml

  art-87654321  Neural Network Architecture Study
                Quality: 0.88 | Confidence: high | Tags: research, architecture

  art-abcdef01  Performance Metrics Analysis
                Quality: 0.82 | Confidence: medium | Tags: metrics
```

## Global Flags

All quality commands support these global flags (inherited from research library):

```
Global Flags:
  --data-dir <path>   DocForge data directory (default: .docforge)
  --verbose           Enable verbose output
  --debug             Enable debug logging
  --no-color          Disable colored output
  --help              Show help for command
```

## Error Messages

| Scenario | Exit Code | Message |
|----------|-----------|---------|
| Score out of range | 1 | `Error: score must be between 0.0 and 1.0, got: {value}` |
| Artifact not found | 2 | `Error: artifact not found: {id}` |
| No quality score | 1 | `Error: artifact {id} has no quality score assigned` |
| Invalid artifact ID | 3 | `Error: invalid artifact ID format: {id}` |
