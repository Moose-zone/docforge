# Implementation Plan: Document Monitoring Agents

**Branch**: `002-document-agents` | **Date**: 2026-01-11 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/002-document-agents/spec.md`

## Summary

Build document monitoring agents for DocForge that validate document style, check research consistency, detect drift, and report coverage. This library extends the Research Library (001-research-library) to provide automated document quality assurance through style validation, LLM-powered consistency analysis, drift detection, and coverage reporting.

**Technical approach**: Go-based library extending the existing research library infrastructure. Uses goldmark for markdown parsing, integrates with configurable LLM providers for semantic consistency analysis, and exposes CLI, SDK, and AI-agent interfaces with equivalent functionality.

## Technical Context

**Language/Version**: Go 1.22+ (matching 001-research-library)
**Primary Dependencies**: Cobra (CLI), goldmark (markdown parsing), LLM client (configurable provider), slog (logging), OpenTelemetry (observability)
**Storage**: File-system based (JSON/YAML configs in .docforge/ directory)
**Testing**: go test with testify assertions
**Target Platform**: Cross-platform (Linux, macOS, Windows)
**Project Type**: Single library project (extends 001-research-library)
**Performance Goals**: Style validation <5s for 500 sections (SC-001), consistency check <30s for 100 artifacts (SC-002)
**Constraints**: Requires LLM API access for consistency checking, depends on 001-research-library
**Scale/Scope**: Documents up to 500 sections, 100+ linked artifacts per document

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Requirement | Status |
|-----------|-------------|--------|
| I. Research-First Foundation | Documents reference research artifacts for consistency | ✅ FR-008-012 enforce research linking |
| II. Audience and Language Awareness | N/A for monitoring layer | ✅ N/A |
| III. Multi-Stage Iteration | Stage artifacts preserved | ✅ Coverage reports track documentation progress |
| IV. Cross-Document Consistency | Inconsistencies detected and flagged automatically | ✅ Core purpose of this library |
| V. Drift Detection and Synchronization | Research changes trigger drift analysis | ✅ FR-013-016 implement drift detection |
| VI. Library-First Architecture | Independently testable, explicit contracts | ✅ Designed as standalone library |
| VII. Multi-Interface Accessibility | CLI, SDK, AI-agent interfaces | ✅ FR-028-030 mandate all three |

**Gate Status**: ✅ PASSED - All applicable principles addressed

## Project Structure

### Documentation (this feature)

```text
specs/002-document-agents/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
└── tasks.md             # Phase 2 output (/speckit.tasks command)
```

### Source Code (repository root)

```text
src/
├── models/              # Existing + new entities (StyleConfig, Violation, DriftRecord, etc.)
├── storage/             # Existing + style config storage
├── search/              # Existing (used for artifact lookups)
├── services/            # Existing + new services (style, consistency, drift, coverage)
├── observability/       # Existing (reused)
├── cli/                 # Existing + new commands (validate, consistency, drift, coverage)
├── parser/              # NEW: Markdown parsing and section extraction
├── style/               # NEW: Style rules engine and default ruleset
├── llm/                 # NEW: LLM provider abstraction and client
└── agents/              # NEW: Agent orchestration for monitoring tasks

pkg/
├── research/            # Existing SDK interface
└── agents/              # NEW: Public SDK interface for document agents

tools/
└── agent/               # Existing + new AI-agent tool definitions
    ├── research-tools.json    # Existing
    └── agent-tools.json       # NEW: Document monitoring tools

tests/
├── unit/                # Unit tests per package
├── integration/         # Cross-package integration tests
└── contract/            # API contract tests
```

**Structure Decision**: Extends existing 001-research-library structure. New packages (`parser/`, `style/`, `llm/`, `agents/`) added to `src/`. New SDK package `pkg/agents/` for public interface. Maintains consistency with established patterns.

## Complexity Tracking

> No violations identified. Design follows constitution principles directly.

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| *None* | - | - |
