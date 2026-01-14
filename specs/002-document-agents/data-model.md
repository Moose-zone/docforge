# Data Model: Document Monitoring Agents

**Feature**: 002-document-agents
**Date**: 2026-01-11
**Source**: [spec.md](./spec.md) Key Entities section

## Entity Relationship Diagram

```
┌─────────────────────────┐       ┌─────────────────────────┐
│   StyleConfiguration    │       │     StyleViolation      │
├─────────────────────────┤       ├─────────────────────────┤
│ id: string              │       │ id: string              │
│ name: string            │       │ documentPath: string    │
│ version: string         │       │ line: int               │
│ extends: string?        │       │ column: int             │
│ rules: StyleRule[]      │──────►│ section: string?        │
│ createdAt: datetime     │       │ ruleId: string          │
│ modifiedAt: datetime    │       │ severity: enum          │
└─────────────────────────┘       │ message: string         │
                                  │ suggestion: string?     │
                                  │ autoFixable: bool       │
                                  └─────────────────────────┘

┌─────────────────────────┐       ┌─────────────────────────┐
│      StyleRule          │       │   ConsistencyReport     │
├─────────────────────────┤       ├─────────────────────────┤
│ id: string              │       │ id: string              │
│ name: string            │       │ documentPath: string    │
│ description: string     │       │ checkedAt: datetime     │
│ category: enum          │       │ overallScore: float     │
│ enabled: bool           │       │ sections: SectionCon... │
│ severity: enum          │       │ llmProvider: string     │
│ options: map            │       │ modelUsed: string       │
│ autoFixable: bool       │       └─────────────────────────┘
└─────────────────────────┘                │
                                           │ contains 0..*
                                           ▼
┌─────────────────────────┐       ┌─────────────────────────┐
│     DriftRecord         │       │  SectionConsistency     │
├─────────────────────────┤       ├─────────────────────────┤
│ linkId: string          │───────│ sectionRef: string      │
│ artifactId: string      │       │ linkedArtifacts: str[]  │
│ artifactVersion: int    │       │ consistencyScore: float │
│ documentPath: string    │       │ issues: ConsistencyIs[] │
│ sectionRef: string      │       │ status: enum            │
│ detectedAt: datetime    │       └─────────────────────────┘
│ acknowledgedAt: datetime│                │
│ acknowledgedBy: string? │                │ contains 0..*
└─────────────────────────┘                ▼
                                  ┌─────────────────────────┐
┌─────────────────────────┐       │   ConsistencyIssue      │
│    CoverageReport       │       ├─────────────────────────┤
├─────────────────────────┤       │ type: enum              │
│ id: string              │       │ severity: enum          │
│ documentPath: string    │       │ documentExcerpt: string │
│ generatedAt: datetime   │       │ researchExcerpt: string │
│ totalSections: int      │       │ explanation: string     │
│ coveredSections: int    │       │ artifactId: string      │
│ coveragePercentage: flt │       └─────────────────────────┘
│ threshold: float?       │
│ thresholdMet: bool      │
│ uncoveredSections: str[]│
│ sectionDetails: SecCov[]│
└─────────────────────────┘
            │
            │ contains 0..*
            ▼
┌─────────────────────────┐
│   SectionCoverage       │
├─────────────────────────┤
│ sectionRef: string      │
│ depth: int              │
│ isCovered: bool         │
│ coverageSource: enum    │
│ linkedArtifactCount: int│
└─────────────────────────┘
```

## Entity Definitions

### StyleConfiguration

A set of rules defining document style requirements.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | string | Yes | Unique config ID: `style-<uuid8>` |
| name | string | Yes | Human-readable name (e.g., "technical-docs") |
| version | string | Yes | Semantic version of the config |
| extends | string | No | ID or path of parent config to extend |
| rules | StyleRule[] | Yes | Array of style rules |
| createdAt | datetime | Yes | When config was created |
| modifiedAt | datetime | Yes | When config was last modified |

**Validation Rules**:
- `id` must match pattern `^style-[a-f0-9]{8}$`
- `name` must be 1-100 characters, alphanumeric with hyphens
- `version` must follow semver format

### StyleRule

Individual rule within a style configuration.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | string | Yes | Unique rule identifier (e.g., "heading-hierarchy") |
| name | string | Yes | Human-readable rule name |
| description | string | Yes | What the rule checks |
| category | RuleCategory | Yes | Category of the rule |
| enabled | bool | Yes | Whether rule is active |
| severity | Severity | Yes | Error level when violated |
| options | map[string]any | No | Rule-specific configuration |
| autoFixable | bool | Yes | Whether violations can be auto-corrected |

**Default Rules (FR-023)**:
1. `heading-hierarchy` - Headings must not skip levels
2. `broken-links` - All links must resolve
3. `list-formatting` - Consistent list markers
4. `code-block-language` - Code blocks must specify language
5. `max-line-length` - Lines under configurable limit
6. `terminology-consistency` - Consistent term usage
7. `passive-voice` - Flag excessive passive voice
8. `sentence-length` - Flag overly long sentences

### StyleViolation

A detected deviation from style rules.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | string | Yes | Unique violation ID: `viol-<uuid8>` |
| documentPath | string | Yes | Path to the document |
| line | int | Yes | Line number (1-indexed) |
| column | int | No | Column number (1-indexed) |
| section | string | No | Section heading where violation occurs |
| ruleId | string | Yes | ID of the violated rule |
| severity | Severity | Yes | Severity from the rule |
| message | string | Yes | Human-readable violation message |
| suggestion | string | No | Suggested correction text |
| autoFixable | bool | Yes | Whether this specific violation can be auto-fixed |

### ConsistencyReport

Analysis of document-to-research alignment.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | string | Yes | Report ID: `conrpt-<uuid8>` |
| documentPath | string | Yes | Path to the analyzed document |
| checkedAt | datetime | Yes | When analysis was performed |
| overallScore | float | Yes | Overall consistency score (0.0-1.0) |
| sections | SectionConsistency[] | Yes | Per-section analysis |
| llmProvider | string | Yes | LLM provider used |
| modelUsed | string | Yes | Specific model used |

### SectionConsistency

Per-section consistency analysis.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| sectionRef | string | Yes | Section heading reference |
| linkedArtifacts | string[] | Yes | IDs of linked research artifacts |
| consistencyScore | float | Yes | Section consistency score (0.0-1.0) |
| issues | ConsistencyIssue[] | Yes | List of detected issues |
| status | ConsistencyStatus | Yes | Overall section status |

### ConsistencyIssue

A specific consistency problem found.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| type | IssueType | Yes | Type of inconsistency |
| severity | Severity | Yes | Severity level |
| documentExcerpt | string | Yes | Relevant text from document |
| researchExcerpt | string | Yes | Relevant text from research |
| explanation | string | Yes | LLM-generated explanation |
| artifactId | string | Yes | Related research artifact ID |

### DriftRecord

Tracking of artifact-to-document drift.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| linkId | string | Yes | ID of the document-artifact link |
| artifactId | string | Yes | Research artifact ID |
| artifactVersion | int | Yes | Version when drift was detected |
| documentPath | string | Yes | Path to affected document |
| sectionRef | string | Yes | Affected section |
| detectedAt | datetime | Yes | When drift was detected |
| acknowledgedAt | datetime | No | When user acknowledged drift |
| acknowledgedBy | string | No | User who acknowledged |

### CoverageReport

Research coverage analysis for a document.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | string | Yes | Report ID: `covrpt-<uuid8>` |
| documentPath | string | Yes | Path to the document |
| generatedAt | datetime | Yes | When report was generated |
| totalSections | int | Yes | Total sections in document |
| coveredSections | int | Yes | Sections with research links |
| coveragePercentage | float | Yes | Percentage covered (0-100) |
| threshold | float | No | Configured threshold if any |
| thresholdMet | bool | Yes | Whether threshold is met |
| uncoveredSections | string[] | Yes | List of uncovered section refs |
| sectionDetails | SectionCoverage[] | Yes | Per-section breakdown |

### SectionCoverage

Coverage details for a single section.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| sectionRef | string | Yes | Section heading reference |
| depth | int | Yes | Heading depth (1-6) |
| isCovered | bool | Yes | Whether section has coverage |
| coverageSource | CoverageSource | Yes | How coverage was determined |
| linkedArtifactCount | int | Yes | Number of linked artifacts |

## Enumerations

### Severity
```go
type Severity string
const (
    SeverityError   Severity = "error"   // Must be fixed
    SeverityWarning Severity = "warning" // Should be fixed
    SeverityInfo    Severity = "info"    // Informational
)
```

### RuleCategory
```go
type RuleCategory string
const (
    RuleCategoryStructural  RuleCategory = "structural"  // Heading, sections
    RuleCategoryFormatting  RuleCategory = "formatting"  // Lists, code blocks
    RuleCategoryLinks       RuleCategory = "links"       // URLs, references
    RuleCategoryLanguage    RuleCategory = "language"    // Grammar, style
)
```

### ConsistencyStatus
```go
type ConsistencyStatus string
const (
    ConsistencyStatusConsistent   ConsistencyStatus = "consistent"   // No issues
    ConsistencyStatusWarning      ConsistencyStatus = "warning"      // Minor issues
    ConsistencyStatusInconsistent ConsistencyStatus = "inconsistent" // Major issues
    ConsistencyStatusUncovered    ConsistencyStatus = "uncovered"    // No linked research
)
```

### IssueType
```go
type IssueType string
const (
    IssueTypeContradiction IssueType = "contradiction" // Direct conflict
    IssueTypeOutdated      IssueType = "outdated"      // Research newer
    IssueTypeUnsupported   IssueType = "unsupported"   // Claim not in research
    IssueTypeConflict      IssueType = "conflict"      // Multiple sources conflict
)
```

### CoverageSource
```go
type CoverageSource string
const (
    CoverageSourceDirect    CoverageSource = "direct"    // Section has own links
    CoverageSourceInherited CoverageSource = "inherited" // Covered by parent
    CoverageSourceNone      CoverageSource = "none"      // Not covered
)
```

## Storage Schema

### Directory Structure

```
.docforge/
├── corpus.json                    # Existing: Corpus metadata
├── artifacts/                     # Existing: Research artifacts
├── links/
│   └── index.json                 # Extended: Now includes drift data
├── index/                         # Existing: Search index
├── style/
│   ├── default.yaml               # Default style configuration
│   └── configs/
│       └── style-<id>.yaml        # Custom style configurations
├── reports/
│   ├── consistency/
│   │   └── conrpt-<id>.json       # Consistency reports
│   └── coverage/
│       └── covrpt-<id>.json       # Coverage reports
└── drift/
    └── records.json               # Drift tracking records
```

### JSON Schemas

**style/default.yaml**:
```yaml
version: "1.0"
name: default
rules:
  - id: heading-hierarchy
    name: Heading Hierarchy
    description: Headings must not skip levels
    category: structural
    enabled: true
    severity: error
    autoFixable: false
  - id: broken-links
    name: Broken Links
    description: All links must resolve
    category: links
    enabled: true
    severity: error
    autoFixable: false
  - id: max-line-length
    name: Maximum Line Length
    description: Lines should not exceed limit
    category: formatting
    enabled: true
    severity: warning
    options:
      limit: 120
    autoFixable: true
```

**drift/records.json**:
```json
{
  "records": [
    {
      "linkId": "lnk-a1b2c3d4",
      "artifactId": "art-550e8400",
      "artifactVersion": 3,
      "documentPath": "docs/design.md",
      "sectionRef": "## Architecture",
      "detectedAt": "2026-01-11T10:00:00Z",
      "acknowledgedAt": null,
      "acknowledgedBy": null
    }
  ]
}
```

**reports/consistency/conrpt-<id>.json**:
```json
{
  "id": "conrpt-12345678",
  "documentPath": "docs/design.md",
  "checkedAt": "2026-01-11T10:30:00Z",
  "overallScore": 0.85,
  "llmProvider": "anthropic",
  "modelUsed": "claude-3-5-sonnet",
  "sections": [
    {
      "sectionRef": "## Architecture",
      "linkedArtifacts": ["art-550e8400", "art-7b3c9d12"],
      "consistencyScore": 0.9,
      "status": "consistent",
      "issues": []
    },
    {
      "sectionRef": "## Performance",
      "linkedArtifacts": ["art-abc12345"],
      "consistencyScore": 0.7,
      "status": "warning",
      "issues": [
        {
          "type": "outdated",
          "severity": "warning",
          "documentExcerpt": "Response time is under 100ms",
          "researchExcerpt": "Latest benchmarks show 150ms average",
          "explanation": "The document claims faster performance than current research supports",
          "artifactId": "art-abc12345"
        }
      ]
    }
  ]
}
```
