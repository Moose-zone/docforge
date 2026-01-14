# Implementation Plan: Research Library

**Branch**: `001-research-library` | **Date**: 2026-01-08 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/001-research-library/spec.md`

## Summary

Build the foundational research artifact management library for DocForge. This library handles structured research artifact creation, storage, versioning, and retrieval with full provenance tracking. It serves as the data layer for all document creation workflows, enabling research reuse and drift detection across documents.

**Technical approach**: Go-based library with Bleve for embedded full-text search, file-system storage for git compatibility, and OpenTelemetry for observability. Exposes CLI, SDK, and AI-agent interfaces with equivalent functionality.

## Technical Context

**Language/Version**: Go 1.22+
**Primary Dependencies**: Cobra (CLI), Bleve (search), OpenTelemetry (observability), slog (logging)
**Storage**: File-system based (JSON files in git-compatible directory structure)
**Testing**: go test with testify assertions
**Target Platform**: Cross-platform (Linux, macOS, Windows)
**Project Type**: Single library project
**Performance Goals**: Search <2s for 10K artifacts (SC-002), artifact creation <30s (SC-001)
**Constraints**: No external database dependencies, single-binary deployment
**Scale/Scope**: 10,000+ artifacts per corpus, single-user/small-team usage

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Requirement | Status |
|-----------|-------------|--------|
| I. Research-First Foundation | Artifacts stored separately, reusable, with provenance | ✅ Core purpose of this library |
| II. Audience and Language Awareness | N/A for library layer | ✅ N/A |
| III. Multi-Stage Iteration | Stage artifacts preserved | ✅ Versioning supports this |
| IV. Cross-Document Consistency | Bidirectional artifact-document links | ✅ FR-006 addresses this |
| V. Drift Detection and Synchronization | Research changes trigger drift analysis | ✅ Lineage tracking enables this |
| VI. Library-First Architecture | Independently testable, explicit contracts | ✅ Designed as standalone library |
| VII. Multi-Interface Accessibility | CLI, SDK, AI-agent interfaces | ✅ FR-010 mandates all three |

**Gate Status**: ✅ PASSED - All applicable principles addressed

## Project Structure

### Documentation (this feature)

```text
specs/001-research-library/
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
├── models/              # Domain entities (Artifact, Version, SourceRef, etc.)
├── storage/             # File-system storage implementation
├── search/              # Bleve search integration
├── services/            # Business logic (create, retrieve, version, link)
├── observability/       # Logging, metrics, tracing setup
└── cli/                 # Cobra CLI commands

pkg/
└── research/            # Public SDK interface

tools/
└── agent/               # AI-agent tool definitions (JSON Schema)

tests/
├── unit/                # Unit tests per package
├── integration/         # Cross-package integration tests
└── contract/            # API contract tests
```

**Structure Decision**: Single library project with clear separation between internal implementation (`src/`) and public SDK (`pkg/research/`). CLI built on top of SDK to ensure interface parity. AI-agent tools defined as JSON Schema files.

## Complexity Tracking

> No violations identified. Design follows constitution principles directly.

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| *None* | - | - |
