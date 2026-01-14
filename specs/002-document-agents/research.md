# Research: Document Monitoring Agents

**Feature**: 002-document-agents
**Date**: 2026-01-11
**Status**: Complete

## Technology Stack Decisions

### Decision 1: Markdown Parser

**Decision**: goldmark (Go markdown parser)

**Rationale**:
- Pure Go implementation, no CGO dependencies
- Full CommonMark compliance (matches spec assumption)
- Extensible AST for custom analysis
- Used by Hugo and other major Go projects
- Supports extensions (tables, task lists, footnotes)

**Alternatives Considered**:
- **blackfriday**: Less actively maintained, not fully CommonMark compliant
- **markdown-it (via CGO)**: Requires CGO, complicates cross-platform builds
- **Custom parser**: Unnecessary complexity when goldmark covers all needs

### Decision 2: LLM Provider Abstraction

**Decision**: Provider-agnostic interface with Anthropic Claude as reference implementation

**Rationale**:
- Allows users to choose their preferred LLM provider (Anthropic, OpenAI, local models)
- Clean interface enables testing with mock providers
- Anthropic Claude offers excellent consistency analysis capabilities
- Environment-based configuration (API keys via env vars)

**Implementation Pattern**:
```go
type LLMProvider interface {
    AnalyzeConsistency(ctx context.Context, req ConsistencyRequest) (*ConsistencyResult, error)
}

type ConsistencyRequest struct {
    DocumentSection string
    ResearchContent string
    AnalysisPrompt  string
}
```

**Alternatives Considered**:
- **Single provider (OpenAI only)**: Less flexible, vendor lock-in
- **LangChain-style chains**: Over-engineered for this use case
- **Direct API calls without abstraction**: Harder to test, no flexibility

### Decision 3: Style Rules Engine

**Decision**: Rule-based engine with configurable severity and auto-correction hints

**Rationale**:
- Deterministic, fast execution (no LLM calls for style checking)
- Each rule is independently testable
- Configuration allows project-specific customization
- Auto-correction hints enable safe automated fixes

**Rule Categories**:
1. **Structural**: Heading hierarchy, section ordering
2. **Formatting**: List consistency, code block language tags, max line length
3. **Links**: Broken link detection, relative vs absolute paths
4. **Language**: Passive voice, sentence length, terminology consistency

**Alternatives Considered**:
- **LLM-based style checking**: Too slow, expensive, and inconsistent for style rules
- **Regex-only rules**: Insufficient for structural analysis
- **External linter integration (markdownlint)**: Less control, additional dependency

### Decision 4: Style Configuration Format

**Decision**: YAML with JSON Schema validation

**Rationale**:
- YAML is more human-readable for configuration files
- JSON Schema provides validation and IDE support
- Matches existing ecosystem conventions (ESLint, Prettier)
- Easy to share/import configurations

**Configuration Structure**:
```yaml
version: "1.0"
extends: "default"  # or path to another config
rules:
  heading-hierarchy:
    enabled: true
    severity: error
  max-line-length:
    enabled: true
    severity: warning
    options:
      limit: 120
```

**Alternatives Considered**:
- **JSON only**: Less readable for humans
- **TOML**: Less common in Go ecosystem
- **Go code config**: Not shareable, requires compilation

### Decision 5: Drift Detection Storage

**Decision**: Extend existing .docforge/links/index.json with drift metadata

**Rationale**:
- Leverages existing link infrastructure from 001-research-library
- No new storage format to manage
- Drift data is inherently tied to links
- Simple JSON updates on artifact modification

**Schema Extension**:
```json
{
  "links": [...],
  "drift": {
    "lnk-abc123": {
      "artifactVersion": 2,
      "documentCheckedVersion": 1,
      "detectedAt": "2026-01-11T10:00:00Z",
      "acknowledgedAt": null
    }
  }
}
```

**Alternatives Considered**:
- **Separate drift database**: Unnecessary complexity
- **In-memory only**: Lost on restart
- **Per-document drift files**: Harder to query across documents

### Decision 6: Coverage Calculation

**Decision**: Section-based with inheritance from parent sections

**Rationale**:
- Aligns with markdown document structure (headings define sections)
- Inheritance rule is intuitive (top-level research covers subsections)
- Simple percentage calculation (covered sections / total sections)
- Configurable threshold warnings

**Algorithm**:
1. Parse document into section tree
2. For each section, check for direct links
3. If no direct links, inherit from parent
4. Calculate coverage percentage
5. Generate report with uncovered sections highlighted

**Alternatives Considered**:
- **Paragraph-level coverage**: Too granular, noisy
- **Word-count weighted coverage**: Overly complex
- **No inheritance**: Would require linking every subsection

### Decision 7: CLI Command Structure

**Decision**: Subcommands under main `dfr` binary (extending research library CLI)

**Rationale**:
- Consistent with 001-research-library CLI structure
- Single binary, no separate installation
- Familiar pattern for users

**Command Structure**:
```
dfr validate <document>        # Style validation
dfr consistency <document>     # Research consistency check
dfr drift [--document <doc>]   # Drift detection report
dfr coverage <document>        # Coverage report
dfr style init                 # Initialize style config
dfr style show                 # Show current style rules
```

**Alternatives Considered**:
- **Separate binary (dfr-agents)**: Fragmented user experience
- **Plugin architecture**: Over-engineered for this scope

## Architecture Decisions

### Layered Architecture (Extending 001-research-library)

```
┌─────────────────────────────────────────────────────────────┐
│                       Interfaces                             │
│  ┌─────────┐  ┌─────────┐  ┌─────────────────────────────┐ │
│  │   CLI   │  │   SDK   │  │      AI Agent Tools         │ │
│  └────┬────┘  └────┬────┘  └────────────┬────────────────┘ │
└───────┼────────────┼───────────────────┼────────────────────┘
        │            │                    │
        └────────────┼────────────────────┘
                     ▼
┌─────────────────────────────────────────────────────────────┐
│                    Agent Services                            │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌───────────────┐  │
│  │  Style   │ │Consistency│ │  Drift   │ │   Coverage    │  │
│  │ Service  │ │  Service  │ │ Service  │ │   Service     │  │
│  └────┬─────┘ └────┬─────┘ └────┬─────┘ └───────┬───────┘  │
└───────┼────────────┼────────────┼───────────────┼───────────┘
        │            │            │               │
        ▼            ▼            ▼               ▼
┌─────────────────────────────────────────────────────────────┐
│                    Infrastructure                            │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌───────────────┐  │
│  │  Parser  │ │   LLM    │ │ Research │ │    Storage    │  │
│  │(goldmark)│ │ Provider │ │ Library  │ │   (configs)   │  │
│  └──────────┘ └──────────┘ └──────────┘ └───────────────┘  │
└─────────────────────────────────────────────────────────────┘
```

### Key Design Patterns

1. **Strategy Pattern**: LLM providers as interchangeable strategies
2. **Visitor Pattern**: Style rules visiting parsed AST nodes
3. **Observer Pattern**: Drift detection observing artifact updates
4. **Composite Pattern**: Document sections as tree structure

## Open Questions (None)

All technical decisions resolved. Ready for Phase 1 design.
