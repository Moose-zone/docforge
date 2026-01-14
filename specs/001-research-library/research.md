# Research: Research Library

**Feature**: 001-research-library
**Date**: 2026-01-08
**Status**: Complete

## Technology Stack Decisions

### Decision 1: Primary Language

**Decision**: Go 1.22+

**Rationale**:
- Industry-standard CLI tooling ecosystem (Cobra used by Kubernetes, GitHub CLI)
- Single-binary deployment with zero runtime dependencies
- First-class cross-platform support (Linux, macOS, Windows)
- Excellent performance for search and file operations
- Strong standard library reduces external dependencies

**Alternatives Considered**:
- **Python**: Better AI/ML ecosystem but slower CLI startup, larger footprint, weaker embedded search options
- **Node.js/TypeScript**: Good middle ground but single-threaded limitations for concurrent indexing
- **Rust**: Excellent performance (Tantivy search) but steeper learning curve, slower compilation

### Decision 2: Full-Text Search Engine

**Decision**: Bleve (embedded Go search library)

**Rationale**:
- Achieves 50-100ms search across 10M+ documents (exceeds SC-002 requirement of <2s for 10K)
- Embedded in-process with no external database dependency
- BM25 scoring with phrase matching and fuzzy search
- Pure Go implementation, git-friendly filesystem storage
- Built-in support for 25+ languages

**Alternatives Considered**:
- **SQLite FTS5**: Good but less flexible scoring, weaker relevance ranking
- **Tantivy (Rust)**: Faster (2x Lucene) but requires CGO bindings or separate process
- **MeiliSearch**: Excellent but external service, not embeddable
- **Elasticsearch**: Overkill for scale, requires external infrastructure

### Decision 3: CLI Framework

**Decision**: Cobra

**Rationale**:
- De facto standard for Go CLI applications
- Built-in help generation, shell completions, subcommand support
- Used by major projects (kubectl, docker, gh)
- Excellent Unix convention compliance

**Alternatives Considered**:
- **urfave/cli**: Good but less ecosystem adoption
- **Kong**: Struct-tag based, less flexible for complex CLIs

### Decision 4: Observability Stack

**Decision**: OpenTelemetry + slog (Go 1.21+ standard library)

**Rationale**:
- OpenTelemetry Go is fully mature with 1.23+ support
- slog provides structured logging as standard library (no external dependency)
- Context-based correlation ID propagation through standard `context` package
- Single SDK for logs, metrics, and traces

**Alternatives Considered**:
- **zap + custom metrics**: Faster logging but more complex setup
- **logrus**: Older, less structured by default

### Decision 5: Storage Format

**Decision**: JSON files in hierarchical directory structure

**Rationale**:
- Git-compatible for version control and collaboration
- Human-readable for debugging and manual inspection
- Easy to backup, migrate, and repair
- No database server required

**Structure**:
```
.docforge/
├── artifacts/
│   ├── art-550e8400/
│   │   ├── artifact.json      # Current state
│   │   └── versions/
│   │       ├── v1.json
│   │       └── v2.json
│   └── art-7b3c9d12/
│       └── ...
├── links/
│   └── links.json             # Document-artifact links index
├── index/
│   └── bleve/                 # Search index directory
└── corpus.json                # Corpus metadata
```

**Alternatives Considered**:
- **SQLite**: Good for queries but harder to diff/merge in git
- **Single large JSON**: Doesn't scale, merge conflicts
- **YAML**: More verbose, slower parsing

### Decision 6: ID Generation

**Decision**: Hybrid format - `art-` prefix + 8-character UUID suffix (e.g., `art-550e8400`)

**Rationale**:
- Human-readable prefix for quick identification
- UUID suffix ensures uniqueness across projects
- Short enough to type/remember, long enough to avoid collisions
- Stable across export/import operations

**Implementation**: Use first 8 characters of UUID v4 (provides ~4 billion unique IDs per prefix)

### Decision 7: AI Agent Interface

**Decision**: JSON Schema tool definitions following Agents.md standard

**Rationale**:
- Language-agnostic, works with any AI agent framework
- Declarative specification of inputs/outputs
- Automatic validation support
- Compatible with Claude, GPT, and other AI assistants

**Alternatives Considered**:
- **LangChain Tools**: Python-specific, adds dependency
- **Custom protocol**: Non-standard, harder adoption

## Architecture Decisions

### Layered Architecture

```
┌─────────────────────────────────────────────────┐
│                   Interfaces                     │
│  ┌─────────┐  ┌─────────┐  ┌─────────────────┐ │
│  │   CLI   │  │   SDK   │  │  AI Agent Tools │ │
│  └────┬────┘  └────┬────┘  └────────┬────────┘ │
└───────┼────────────┼────────────────┼──────────┘
        │            │                │
        └────────────┼────────────────┘
                     ▼
┌─────────────────────────────────────────────────┐
│                  Services                        │
│  ┌──────────┐ ┌──────────┐ ┌─────────────────┐ │
│  │ Artifact │ │ Lineage  │ │ Import/Export   │ │
│  │ Service  │ │ Service  │ │ Service         │ │
│  └────┬─────┘ └────┬─────┘ └────────┬────────┘ │
└───────┼────────────┼────────────────┼──────────┘
        │            │                │
        └────────────┼────────────────┘
                     ▼
┌─────────────────────────────────────────────────┐
│                Infrastructure                    │
│  ┌──────────┐ ┌──────────┐ ┌─────────────────┐ │
│  │ Storage  │ │  Search  │ │  Observability  │ │
│  │  (JSON)  │ │ (Bleve)  │ │ (OpenTelemetry) │ │
│  └──────────┘ └──────────┘ └─────────────────┘ │
└─────────────────────────────────────────────────┘
```

### Key Design Patterns

1. **Repository Pattern**: Storage layer abstracts file operations
2. **Service Layer**: Business logic isolated from interfaces
3. **Command Pattern**: CLI commands map to service operations
4. **Event Sourcing (Light)**: Versions stored as immutable snapshots

## Open Questions (None)

All technical decisions resolved. Ready for Phase 1 design.
