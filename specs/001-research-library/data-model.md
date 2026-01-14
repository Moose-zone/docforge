# Data Model: Research Library

**Feature**: 001-research-library
**Date**: 2026-01-08
**Source**: [spec.md](./spec.md) Key Entities section

## Entity Relationship Diagram

```
┌─────────────────────┐       ┌─────────────────────┐
│   ResearchCorpus    │       │   DocumentLink      │
├─────────────────────┤       ├─────────────────────┤
│ id: string          │       │ id: string          │
│ name: string        │       │ artifactId: string  │──┐
│ description: string │       │ documentId: string  │  │
│ createdAt: datetime │       │ sectionRef: string  │  │
│ modifiedAt: datetime│       │ linkType: enum      │  │
└─────────┬───────────┘       │ createdAt: datetime │  │
          │                   └─────────────────────┘  │
          │ contains 0..*                              │
          ▼                                            │
┌─────────────────────┐                               │
│  ResearchArtifact   │◄──────────────────────────────┘
├─────────────────────┤       links to 0..*
│ id: string          │
│ title: string       │
│ content: string     │
│ contentStatus: enum │
│ sourceRef: SourceRef│──────┐
│ retrievalDate: date │      │
│ confidence: enum    │      │
│ tags: string[]      │      │
│ version: int        │      │
│ createdAt: datetime │      │
│ modifiedAt: datetime│      │
│ deletedAt: datetime?│      │
└─────────┬───────────┘      │
          │                   │
          │ has 1..*          │
          ▼                   ▼
┌─────────────────────┐  ┌─────────────────────┐
│  ArtifactVersion    │  │   SourceReference   │
├─────────────────────┤  ├─────────────────────┤
│ version: int        │  │ url: string?        │
│ content: string     │  │ filePath: string?   │
│ timestamp: datetime │  │ sourceType: enum    │
│ changeSummary: str  │  │ accessDate: datetime│
│ parentVersion: int? │  │ availability: enum  │
└─────────────────────┘  └─────────────────────┘
```

## Entity Definitions

### ResearchArtifact

The core entity representing a piece of captured research.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | string | Yes | Hybrid format: `art-<uuid8>` (e.g., `art-550e8400`) |
| title | string | Yes | Human-readable title for the artifact |
| content | string | No | Full text content (empty if contentStatus=pending) |
| contentStatus | ContentStatus | Yes | Current state: `complete`, `pending`, `deleted` |
| sourceRef | SourceReference | Yes | Where the research originated |
| retrievalDate | datetime | Yes | When content was captured (defaults to creation time) |
| confidence | ConfidenceLevel | Yes | User-assigned confidence: `high`, `medium`, `low` |
| tags | string[] | No | User-defined labels (defaults to empty) |
| version | int | Yes | Current version number (starts at 1) |
| createdAt | datetime | Yes | When artifact was first created |
| modifiedAt | datetime | Yes | When artifact was last modified |
| deletedAt | datetime | No | Soft delete timestamp (null if active) |

**Validation Rules**:
- `id` must match pattern `^art-[a-f0-9]{8}$`
- `title` must be 1-500 characters
- `content` required when `contentStatus` is `complete`
- `version` must be >= 1
- `deletedAt` set only when `contentStatus` is `deleted`

**State Transitions**:
```
                    ┌─────────┐
    create ────────►│ pending │
    (fetch fail)    └────┬────┘
                         │ retry-fetch (success)
                         ▼
    create ────────►┌──────────┐
    (success)       │ complete │◄────── update
                    └────┬─────┘
                         │ delete
                         ▼
                    ┌─────────┐
                    │ deleted │
                    └─────────┘
```

### ArtifactVersion

A historical snapshot of an artifact at a point in time.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| version | int | Yes | Version number (1, 2, 3, ...) |
| content | string | Yes | Content snapshot at this version |
| timestamp | datetime | Yes | When this version was created |
| changeSummary | string | No | Brief description of changes |
| parentVersion | int | No | Previous version number (null for v1) |

**Validation Rules**:
- `version` must be >= 1
- `parentVersion` must be `version - 1` (or null for v1)
- Versions are immutable once created

### SourceReference

Metadata about where research originated.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| url | string | No | Web URL if source is online |
| filePath | string | No | Local file path if source is file |
| sourceType | SourceType | Yes | Type of source |
| accessDate | datetime | Yes | When source was last accessed |
| availability | Availability | Yes | Current accessibility status |

**Validation Rules**:
- Either `url` or `filePath` must be provided (not both, not neither) for `web` and `document` types
- `url` must be valid URL format when provided
- `interview` and `observation` types don't require url/filePath

### DocumentLink

A connection between an artifact and a document section.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | string | Yes | Unique link ID: `lnk-<uuid8>` |
| artifactId | string | Yes | Reference to ResearchArtifact.id |
| documentId | string | Yes | External document identifier |
| sectionRef | string | Yes | Section within document (e.g., "## Introduction") |
| linkType | LinkType | Yes | Relationship type |
| createdAt | datetime | Yes | When link was established |

**Validation Rules**:
- `artifactId` must reference existing artifact
- `sectionRef` should follow document heading format

### ResearchCorpus

A collection of related artifacts for a project or topic.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | string | Yes | Corpus ID: `corpus-<uuid8>` |
| name | string | Yes | Human-readable corpus name |
| description | string | No | Purpose and scope of corpus |
| createdAt | datetime | Yes | When corpus was created |
| modifiedAt | datetime | Yes | When corpus was last modified |

**Note**: Artifact-to-corpus membership tracked via artifact storage location (directory structure).

## Enumerations

### ContentStatus
```go
type ContentStatus string
const (
    ContentStatusComplete ContentStatus = "complete"
    ContentStatusPending  ContentStatus = "pending"
    ContentStatusDeleted  ContentStatus = "deleted"
)
```

### ConfidenceLevel
```go
type ConfidenceLevel string
const (
    ConfidenceHigh   ConfidenceLevel = "high"   // Verified from authoritative source
    ConfidenceMedium ConfidenceLevel = "medium" // Reasonable source, not verified
    ConfidenceLow    ConfidenceLevel = "low"    // Uncertain, needs verification
)
```

### SourceType
```go
type SourceType string
const (
    SourceTypeWeb         SourceType = "web"         // Web page/article
    SourceTypeDocument    SourceType = "document"    // PDF, Word doc, etc.
    SourceTypeInterview   SourceType = "interview"   // Person/expert interview
    SourceTypeObservation SourceType = "observation" // Direct observation/notes
)
```

### Availability
```go
type Availability string
const (
    AvailabilityAvailable   Availability = "available"   // Source accessible
    AvailabilityUnavailable Availability = "unavailable" // Source not accessible
    AvailabilityUnknown     Availability = "unknown"     // Not checked recently
)
```

### LinkType
```go
type LinkType string
const (
    LinkTypeSupports    LinkType = "supports"    // Artifact supports document claim
    LinkTypeContradicts LinkType = "contradicts" // Artifact contradicts document claim
    LinkTypeRelated     LinkType = "related"     // General relationship
)
```

## Storage Schema

### Directory Structure

```
.docforge/
├── corpus.json                    # Corpus metadata
├── artifacts/
│   ├── art-550e8400/
│   │   ├── artifact.json          # Current artifact state
│   │   └── versions/
│   │       ├── 1.json             # Version 1 snapshot
│   │       └── 2.json             # Version 2 snapshot
│   └── art-7b3c9d12/
│       └── ...
├── links/
│   └── index.json                 # All document links
└── index/
    └── bleve/                     # Search index (Bleve managed)
```

### JSON Schemas

**artifact.json**:
```json
{
  "id": "art-550e8400",
  "title": "Go CLI Best Practices",
  "content": "Full article content...",
  "contentStatus": "complete",
  "sourceRef": {
    "url": "https://example.com/article",
    "sourceType": "web",
    "accessDate": "2026-01-08T10:30:00Z",
    "availability": "available"
  },
  "retrievalDate": "2026-01-08T10:30:00Z",
  "confidence": "high",
  "tags": ["go", "cli", "best-practices"],
  "version": 2,
  "createdAt": "2026-01-08T10:30:00Z",
  "modifiedAt": "2026-01-08T14:45:00Z",
  "deletedAt": null
}
```

**versions/N.json**:
```json
{
  "version": 1,
  "content": "Original content...",
  "timestamp": "2026-01-08T10:30:00Z",
  "changeSummary": "Initial capture",
  "parentVersion": null
}
```

**links/index.json**:
```json
{
  "links": [
    {
      "id": "lnk-a1b2c3d4",
      "artifactId": "art-550e8400",
      "documentId": "doc-xyz",
      "sectionRef": "## Technical Approach",
      "linkType": "supports",
      "createdAt": "2026-01-08T15:00:00Z"
    }
  ]
}
```

## Indexing Strategy

### Bleve Index Fields

| Field | Indexed | Stored | Analyzer |
|-------|---------|--------|----------|
| id | Yes (keyword) | Yes | - |
| title | Yes (text) | Yes | Standard |
| content | Yes (text) | No | Standard |
| tags | Yes (keyword) | Yes | - |
| confidence | Yes (keyword) | Yes | - |
| sourceType | Yes (keyword) | Yes | - |
| retrievalDate | Yes (datetime) | Yes | - |
| contentStatus | Yes (keyword) | Yes | - |

**Note**: Full content not stored in index to save space; retrieved from JSON files on match.
