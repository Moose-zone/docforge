# Implementation Plan: PR/FAQ Workflow

**Branch**: `004-prfaq-workflow` | **Date**: 2026-01-14 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/004-prfaq-workflow/spec.md`

## Summary

Implement a managed workflow that transforms user writing prompts into complete Amazon-style PR/FAQ documents. The workflow automatically generates research artifacts via web search and LLM synthesis, scores them for quality, builds a structured PR/FAQ document with all standard sections (headline, problem, solution, FAQs), and produces a citations page linking all claims to supporting research. Integrates with the existing Research Library (001) for artifact storage and Quality Score feature (003) for artifact assessment.

## Technical Context

**Language/Version**: Go 1.24.0
**Primary Dependencies**: Cobra (CLI), Bleve (search), OpenTelemetry (observability), slog (logging), goldmark (markdown)
**Storage**: File-based JSON storage (consistent with 001-research-library)
**Testing**: go test with table-driven tests
**Target Platform**: Linux, macOS, Windows (cross-platform CLI)
**Project Type**: Single project (CLI tool with library architecture)
**Performance Goals**: Complete PR/FAQ generation in under 10 minutes (per SC-001)
**Constraints**: Must work offline for document generation once research is gathered
**Scale/Scope**: Single-user CLI tool, one workflow session at a time

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Research-First Foundation | ✅ PASS | Workflow generates research artifacts BEFORE document creation. Research stored separately via 001-research-library. All document claims linked to research. |
| II. Audience and Language Awareness | ✅ PASS | Target audience inferred from prompt or defaults to "internal stakeholders" (FR-016). Stored in WritingPrompt and PRFAQDocument models. |
| III. Multi-Stage Iteration | ✅ PASS | Workflow has explicit stages: prompt analysis → research generation → scoring → document building → citations. Progress tracking per FR-009. |
| IV. Cross-Document Consistency | ✅ PASS | Citations system ensures facts reference research artifacts. Terminology consistency via shared research corpus. |
| V. Drift Detection and Synchronization | ✅ PASS | Leverages existing 002-document-agents via DocumentLink records. CLI `prfaq check` command exposes drift status for cited research. |
| VI. Library-First Architecture | ✅ PASS | Will implement as composable services: PromptAnalyzer, ResearchGenerator, QualityScorer (003), DocumentBuilder, CitationGenerator. Each testable independently. |
| VII. Multi-Interface Accessibility | ✅ PASS | CLI with JSON output format. Library functions exposed for SDK usage. AI agent integration via tool definitions. |

**Gate Status**: PASSED - Proceed to Phase 0

## Project Structure

### Documentation (this feature)

```text
specs/004-prfaq-workflow/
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
├── models/
│   ├── artifact.go          # Existing - research artifacts
│   ├── links.go             # Existing - artifact-document links
│   ├── workflow.go          # NEW - workflow session state
│   ├── prfaq.go             # NEW - PR/FAQ document model
│   └── citation.go          # NEW - citation model
├── services/
│   ├── artifact.go          # Existing - artifact CRUD
│   ├── links.go             # Existing - link management
│   ├── quality/             # Existing (003) - quality scoring
│   ├── workflow/            # NEW - workflow orchestration
│   │   ├── workflow.go      # Workflow state machine
│   │   ├── analyzer.go      # Prompt analysis
│   │   ├── researcher.go    # Research generation
│   │   └── builder.go       # Document building
│   └── citation/            # NEW - citation management
│       └── generator.go     # Citations page generation
├── cli/
│   └── workflow/            # NEW - workflow CLI commands
│       ├── start.go         # Start workflow from prompt
│       ├── status.go        # Check workflow progress
│       └── regenerate.go    # Regenerate sections
├── llm/
│   └── client.go            # Existing - LLM integration
└── agents/
    └── prfaq/               # NEW - PR/FAQ generation agent
        └── agent.go

pkg/
├── research/                # Existing - research library SDK
└── prfaq/                   # NEW - PR/FAQ workflow SDK
    ├── workflow.go
    ├── document.go
    └── citations.go

tests/
├── contract/
│   └── prfaq/               # NEW - contract tests
├── integration/
│   └── workflow/            # NEW - workflow integration tests
└── unit/
    └── services/
        └── workflow/        # NEW - workflow unit tests
```

**Structure Decision**: Follows existing single-project structure. New workflow functionality added as services under `src/services/workflow/` with corresponding CLI commands and SDK package.

## Complexity Tracking

> No constitution violations requiring justification.

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| N/A | N/A | N/A |
