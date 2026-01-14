# Data Model: Artifact Quality Score

**Feature**: 003-artifact-quality-score
**Date**: 2026-01-13

## Entities

### QualityScore

Represents the current quality assessment for an artifact.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `value` | float64 | Yes | Score between 0.0 and 1.0 (4 decimal precision) |
| `assessor` | string | Yes | Identity of who assigned the score |
| `timestamp` | datetime | Yes | When the score was assigned |

**Validation Rules**:
- `value` must be >= 0.0 and <= 1.0
- `value` is stored with 4 decimal places of precision
- `assessor` must be non-empty string
- `timestamp` must be valid ISO 8601 datetime

### QualityScoreHistoryEntry

Represents a single change in quality score history.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `previousScore` | float64 | No | Score before this change (null for first assessment) |
| `newScore` | float64 | Yes | Score after this change |
| `reason` | string | No | Explanation for the score change |
| `assessor` | string | Yes | Identity of who made the change |
| `timestamp` | datetime | Yes | When the change was made |

**Validation Rules**:
- `previousScore` is null only for the first entry in history
- `newScore` follows same validation as QualityScore.value
- `reason` is optional but recommended (max 1000 characters)
- History entries are append-only (immutable once written)

### ArtifactQualityData

Container for an artifact's quality score and history.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `artifactId` | string | Yes | Reference to the artifact (art-XXXXXXXX format) |
| `currentScore` | QualityScore | No | Current quality score (null if never assessed) |
| `history` | []QualityScoreHistoryEntry | Yes | Complete history of score changes (empty if never assessed) |

**Validation Rules**:
- `artifactId` must match existing artifact ID pattern
- `currentScore` is null only when `history` is empty
- If `currentScore` exists, it must match the last entry in `history`

## Relationships

```
┌─────────────────────┐
│     Artifact        │
│  (existing entity)  │
└─────────┬───────────┘
          │ 1
          │
          │ 0..1
┌─────────▼───────────┐
│ ArtifactQualityData │
│  - currentScore     │
│  - history[]        │
└─────────────────────┘
```

- Each Artifact has zero or one ArtifactQualityData
- Quality data is stored separately from artifact data
- Artifact can exist without quality data (unassessed state)
- Deleting an artifact should delete its quality data

## State Transitions

### Quality Assessment Lifecycle

```
┌───────────────┐
│  Unassessed   │ (no quality.json file)
└───────┬───────┘
        │ set score
        ▼
┌───────────────┐
│   Assessed    │ (currentScore exists)
└───────┬───────┘
        │ update score
        ▼
┌───────────────┐
│   Assessed    │ (currentScore updated, history appended)
└───────────────┘
```

**Notes**:
- No explicit "delete score" transition; scores persist indefinitely
- Re-assessment always preserves history
- Concurrent updates result in last-write-wins by timestamp

## Storage Format

### File Location

```
.docforge/artifacts/{artifact-id}/quality.json
```

### JSON Schema

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "type": "object",
  "properties": {
    "artifactId": {
      "type": "string",
      "pattern": "^art-[a-f0-9]{8}$"
    },
    "currentScore": {
      "type": ["object", "null"],
      "properties": {
        "value": {
          "type": "number",
          "minimum": 0,
          "maximum": 1
        },
        "assessor": {
          "type": "string",
          "minLength": 1
        },
        "timestamp": {
          "type": "string",
          "format": "date-time"
        }
      },
      "required": ["value", "assessor", "timestamp"]
    },
    "history": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "previousScore": {
            "type": ["number", "null"],
            "minimum": 0,
            "maximum": 1
          },
          "newScore": {
            "type": "number",
            "minimum": 0,
            "maximum": 1
          },
          "reason": {
            "type": ["string", "null"],
            "maxLength": 1000
          },
          "assessor": {
            "type": "string",
            "minLength": 1
          },
          "timestamp": {
            "type": "string",
            "format": "date-time"
          }
        },
        "required": ["newScore", "assessor", "timestamp"]
      }
    }
  },
  "required": ["artifactId", "history"]
}
```

### Example Data

**First Assessment**:
```json
{
  "artifactId": "art-12345678",
  "currentScore": {
    "value": 0.85,
    "assessor": "researcher@lab.edu",
    "timestamp": "2026-01-13T10:30:00Z"
  },
  "history": [
    {
      "previousScore": null,
      "newScore": 0.85,
      "reason": "Initial quality assessment based on peer-reviewed source",
      "assessor": "researcher@lab.edu",
      "timestamp": "2026-01-13T10:30:00Z"
    }
  ]
}
```

**After Score Update**:
```json
{
  "artifactId": "art-12345678",
  "currentScore": {
    "value": 0.65,
    "assessor": "reviewer@lab.edu",
    "timestamp": "2026-01-15T14:00:00Z"
  },
  "history": [
    {
      "previousScore": null,
      "newScore": 0.85,
      "reason": "Initial quality assessment based on peer-reviewed source",
      "assessor": "researcher@lab.edu",
      "timestamp": "2026-01-13T10:30:00Z"
    },
    {
      "previousScore": 0.85,
      "newScore": 0.65,
      "reason": "Downgraded after finding methodological issues in source study",
      "assessor": "reviewer@lab.edu",
      "timestamp": "2026-01-15T14:00:00Z"
    }
  ]
}
```

## Index Integration

### Bleve Search Index Updates

Add quality score to artifact index document:

| Index Field | Type | Source | Notes |
|-------------|------|--------|-------|
| `qualityScore` | numeric | currentScore.value | Null if unassessed |
| `qualityAssessor` | keyword | currentScore.assessor | For filtering by assessor |
| `qualityTimestamp` | datetime | currentScore.timestamp | For recency queries |

**Query Patterns**:
- Range query: `qualityScore:>=0.8` (high-quality artifacts)
- Range query: `qualityScore:[0.2 TO 0.5]` (moderate-quality range)
- Null handling: Unassessed artifacts excluded from score range queries
