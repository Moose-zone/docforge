# Data Model: PR/FAQ Workflow

**Feature**: 004-prfaq-workflow
**Date**: 2026-01-14
**Phase**: 1 (Design)

## Overview

This document defines the data models for the PR/FAQ workflow feature. Models follow existing conventions from 001-research-library (ID patterns, validation, timestamps) and integrate with 003-artifact-quality-score.

---

## New Enums

### WorkflowStage

Represents the current stage of the PR/FAQ generation workflow.

```go
type WorkflowStage string

const (
    WorkflowStagePromptAnalysis  WorkflowStage = "prompt_analysis"   // Analyzing input prompt
    WorkflowStageResearchPlan    WorkflowStage = "research_plan"     // Planning research topics
    WorkflowStageResearchGather  WorkflowStage = "research_gather"   // Gathering research via web search
    WorkflowStageResearchScore   WorkflowStage = "research_score"    // Scoring research artifacts
    WorkflowStageDocumentBuild   WorkflowStage = "document_build"    // Building PR/FAQ sections
    WorkflowStageCitationGen     WorkflowStage = "citation_gen"      // Generating citations page
    WorkflowStageComplete        WorkflowStage = "complete"          // Workflow finished successfully
    WorkflowStageFailed          WorkflowStage = "failed"            // Workflow failed with error
)
```

### PRFAQSection

Identifies sections of the PR/FAQ document.

```go
type PRFAQSection string

const (
    PRFAQSectionHeadline    PRFAQSection = "headline"
    PRFAQSectionSubheadline PRFAQSection = "subheadline"
    PRFAQSectionSummary     PRFAQSection = "summary"
    PRFAQSectionProblem     PRFAQSection = "problem"
    PRFAQSectionSolution    PRFAQSection = "solution"
    PRFAQSectionQuote       PRFAQSection = "customer_quote"
    PRFAQSectionCTA         PRFAQSection = "call_to_action"
    PRFAQSectionFAQ         PRFAQSection = "faq"
    PRFAQSectionCitations   PRFAQSection = "citations"
)
```

### ClaimVerification

Status of claim verification against research.

```go
type ClaimVerification string

const (
    ClaimVerified   ClaimVerification = "verified"   // Supported by research
    ClaimUnverified ClaimVerification = "unverified" // No supporting research found
    ClaimConflicted ClaimVerification = "conflicted" // Research sources conflict
)
```

---

## Core Models

### WritingPrompt

The initial user input that starts the workflow.

```go
// ID pattern: prm-<8 hex chars>
type WritingPrompt struct {
    ID             string    `json:"id"`             // prm-xxxxxxxx
    Text           string    `json:"text"`           // Raw prompt text (min 50 chars)
    TargetAudience string    `json:"targetAudience"` // e.g., "internal stakeholders", "executives", "engineering team"
    CreatedAt      time.Time `json:"createdAt"`
    Author         string    `json:"author,omitempty"`
}
```

**Validation Rules**:
- ID must match pattern `prm-[a-f0-9]{8}`
- Text must be at least 50 characters (FR-001)
- TargetAudience defaults to "internal stakeholders" if not specified (FR-016)
- CreatedAt is required

---

### WorkflowSession

Represents a single PR/FAQ generation session.

```go
// ID pattern: wfs-<8 hex chars>
type WorkflowSession struct {
    ID             string          `json:"id"`             // wfs-xxxxxxxx
    PromptID       string          `json:"promptId"`       // Reference to WritingPrompt
    Stage          WorkflowStage   `json:"stage"`
    Progress       float64         `json:"progress"`       // 0.0 to 1.0
    StageStartedAt time.Time       `json:"stageStartedAt"`
    CreatedAt      time.Time       `json:"createdAt"`
    CompletedAt    *time.Time      `json:"completedAt,omitempty"`
    Error          *WorkflowError  `json:"error,omitempty"`

    // References to generated artifacts
    ResearchTopics  []string       `json:"researchTopics"`    // Identified topics
    ArtifactIDs     []string       `json:"artifactIds"`       // Generated art-xxxxxxxx IDs
    DocumentID      string         `json:"documentId"`        // Generated prfaq-xxxxxxxx ID
}
```

**Validation Rules**:
- ID must match pattern `wfs-[a-f0-9]{8}`
- PromptID must be valid WritingPrompt ID
- Progress must be 0.0-1.0
- Stage must be valid WorkflowStage
- CreatedAt is required

---

### WorkflowError

Error information when workflow fails.

```go
type WorkflowError struct {
    Stage     WorkflowStage `json:"stage"`     // Stage where error occurred
    Message   string        `json:"message"`
    Code      string        `json:"code,omitempty"`
    Timestamp time.Time     `json:"timestamp"`
}
```

---

### ResearchTopic

A topic identified from prompt analysis requiring research.

```go
type ResearchTopic struct {
    Topic       string   `json:"topic"`       // Topic name
    Queries     []string `json:"queries"`     // Search queries to execute
    Priority    int      `json:"priority"`    // 1 = highest priority
    ArtifactIDs []string `json:"artifactIds"` // Generated artifact IDs
}
```

---

### PRFAQDocument

The generated PR/FAQ document.

```go
// ID pattern: prfaq-<8 hex chars>
type PRFAQDocument struct {
    ID             string               `json:"id"`             // prfaq-xxxxxxxx
    SessionID      string               `json:"sessionId"`      // Reference to WorkflowSession
    Title          string               `json:"title"`          // Document title
    TargetAudience string               `json:"targetAudience"` // Inherited from prompt or inferred (FR-016)
    Sections       map[PRFAQSection]SectionContent `json:"sections"`
    FAQEntries     []FAQEntry           `json:"faqEntries"`
    Citations      []Citation           `json:"citations"`
    CreatedAt      time.Time            `json:"createdAt"`
    ModifiedAt     time.Time            `json:"modifiedAt"`
}
```

**Validation Rules**:
- ID must match pattern `prfaq-[a-f0-9]{8}`
- SessionID must be valid WorkflowSession ID
- Must have at least headline, problem, solution sections (FR-006)
- Must have at least 3 FAQ entries (FR-013)

---

### SectionContent

Content for a PR/FAQ section with claim tracking.

```go
type SectionContent struct {
    Section      PRFAQSection        `json:"section"`
    Content      string              `json:"content"`      // Markdown content
    Claims       []Claim             `json:"claims"`       // Identified claims
    GeneratedAt  time.Time           `json:"generatedAt"`
    Regenerated  bool                `json:"regenerated"`  // FR-014: section was regenerated
}
```

---

### Claim

A factual claim within the document.

```go
type Claim struct {
    ID             string            `json:"id"`             // clm-xxxxxxxx
    Text           string            `json:"text"`           // The claim text
    Section        PRFAQSection      `json:"section"`        // Which section contains this
    Verification   ClaimVerification `json:"verification"`
    ArtifactIDs    []string          `json:"artifactIds"`    // Supporting artifacts
}
```

**Validation Rules**:
- ID must match pattern `clm-[a-f0-9]{8}`
- If Verification is "unverified", document marks this per FR-015

---

### FAQEntry

A single FAQ question and answer.

```go
type FAQEntry struct {
    ID           string   `json:"id"`           // faq-xxxxxxxx
    Question     string   `json:"question"`
    Answer       string   `json:"answer"`
    Category     string   `json:"category"`     // "customer" or "internal"
    ArtifactIDs  []string `json:"artifactIds"`  // Supporting research
    Order        int      `json:"order"`        // Display order
}
```

---

### Citation

A citation entry linking document claims to research.

```go
// ID pattern: cit-<8 hex chars>
type Citation struct {
    ID           string       `json:"id"`           // cit-xxxxxxxx
    ArtifactID   string       `json:"artifactId"`   // art-xxxxxxxx
    ArtifactTitle string      `json:"artifactTitle"`
    SourceURL    string       `json:"sourceUrl,omitempty"`
    QualityScore *float64     `json:"qualityScore"` // From 003-quality-score
    Sections     []PRFAQSection `json:"sections"`   // Sections citing this
    ClaimIDs     []string     `json:"claimIds"`     // Claims supported
    Order        int          `json:"order"`        // Display order in citations
}
```

**Validation Rules**:
- ID must match pattern `cit-[a-f0-9]{8}`
- ArtifactID must be valid artifact ID
- QualityScore if present must be 0.0-1.0

---

## Entity Relationships

```text
WritingPrompt (1) -----> (1) WorkflowSession
                              |
                              |----> (n) Artifact (via ArtifactIDs)
                              |
                              +----> (1) PRFAQDocument
                                          |
                                          |----> (n) SectionContent
                                          |           |
                                          |           +----> (n) Claim
                                          |
                                          |----> (n) FAQEntry
                                          |
                                          +----> (n) Citation
                                                      |
                                                      +----> (1) Artifact
```

---

## Storage Structure

Following the existing `.docforge/` pattern:

```text
.docforge/
├── artifacts/           # Existing (001-research-library)
│   └── art-xxxxxxxx.json
├── quality/             # Existing (003-artifact-quality-score)
│   └── art-xxxxxxxx.json
├── prompts/             # NEW
│   └── prm-xxxxxxxx.json
├── sessions/            # NEW
│   └── wfs-xxxxxxxx.json
├── documents/           # NEW
│   └── prfaq-xxxxxxxx.json
└── index/               # Existing (Bleve search)
```

---

## Integration Points

### With 001-research-library

- Research artifacts created during workflow use existing `Artifact` model
- Stored in `.docforge/artifacts/`
- Full-text indexed in Bleve

### With 003-artifact-quality-score

- Quality scores retrieved from `ArtifactQualityData`
- Scores displayed in citations (Citation.QualityScore)
- Low-confidence artifacts flagged in document

### With Document Links

- Use existing `DocumentLink` model to connect artifacts to PRFAQDocument
- LinkType = "supports" for research backing claims
- Enables drift detection for future iterations

---

## ID Generation

All IDs follow existing pattern from `src/models/id.go`:

```go
func GeneratePromptID() string     { return "prm-" + randomHex(8) }
func GenerateSessionID() string    { return "wfs-" + randomHex(8) }
func GeneratePRFAQID() string      { return "prfaq-" + randomHex(8) }
func GenerateClaimID() string      { return "clm-" + randomHex(8) }
func GenerateCitationID() string   { return "cit-" + randomHex(8) }
func GenerateFAQID() string        { return "faq-" + randomHex(8) }
```
