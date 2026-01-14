# Tasks: Research Library

**Input**: Design documents from `/specs/001-research-library/`
**Prerequisites**: plan.md, spec.md, data-model.md, contracts/

**Tests**: Tests are NOT explicitly requested in the specification. Test tasks are omitted. Add them if TDD is desired.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story?] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

Based on plan.md structure:
- Source: `src/` (models, storage, search, services, observability, cli)
- Public SDK: `pkg/research/`
- Agent tools: `tools/agent/`
- Tests: `tests/` (unit, integration, contract)

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [x] T001 Create Go module and project structure per plan.md in go.mod
- [x] T002 Initialize Go project with dependencies (Cobra, Bleve, OpenTelemetry, testify) in go.mod
- [x] T003 [P] Configure golangci-lint with .golangci.yml
- [x] T004 [P] Create Makefile with build, test, lint targets
- [x] T005 [P] Create .gitignore for Go project and Bleve index files

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [x] T006 [P] Define enum types (ContentStatus, ConfidenceLevel, SourceType, Availability, LinkType) in src/models/enums.go
- [x] T007 [P] Define Artifact struct with validation in src/models/artifact.go
- [x] T008 [P] Define ArtifactVersion struct in src/models/version.go
- [x] T009 [P] Define SourceReference struct with validation in src/models/source.go
- [x] T010 [P] Define DocumentLink struct in src/models/link.go
- [x] T011 [P] Define ResearchCorpus struct in src/models/corpus.go
- [x] T012 Implement ID generator (hybrid format art-<uuid8>) in src/models/id.go
- [x] T013 Implement file-system storage interface in src/storage/storage.go
- [x] T014 Implement JSON file read/write operations in src/storage/json.go
- [x] T015 Implement directory structure management (.docforge/artifacts/, links/, index/) in src/storage/dirs.go
- [x] T016 [P] Setup slog structured logging with correlation IDs in src/observability/logging.go
- [x] T017 [P] Setup OpenTelemetry tracing provider in src/observability/tracing.go
- [x] T018 [P] Setup OpenTelemetry metrics provider in src/observability/metrics.go
- [x] T019 Define SDK Client interface in pkg/research/client.go
- [x] T020 Implement NewClient constructor with options in pkg/research/client.go
- [x] T021 Setup Cobra root command with global flags in src/cli/root.go
- [x] T022 Implement output formatter (JSON/text) in src/cli/output.go

**Checkpoint**: Foundation ready - user story implementation can now begin

---

## Phase 3: User Story 1 - Create Research Artifact (Priority: P1) 🎯 MVP

**Goal**: Enable researchers to capture information from sources with full provenance metadata

**Independent Test**: Create artifact from URL/file/text and verify all metadata captured correctly

### Implementation for User Story 1

- [x] T023 [US1] Implement ArtifactService.Create with ID generation in src/services/artifact.go
- [x] T024 [US1] Implement content fetcher for URL sources in src/services/fetcher.go
- [x] T025 [US1] Implement file content reader for document sources in src/services/fetcher.go
- [x] T026 [US1] Handle metadata-only creation for fetch failures (pending status) in src/services/artifact.go
- [x] T027 [US1] Implement default value handling (confidence: medium, tags: empty) in src/services/artifact.go
- [x] T028 [US1] Implement artifact storage save operation in src/storage/artifact.go
- [x] T029 [US1] Implement ArtifactService.Get for retrieval in src/services/artifact.go
- [x] T030 [US1] Implement ArtifactService.RetryFetch for pending artifacts in src/services/artifact.go
- [x] T031 [US1] Implement SDK CreateArtifact method in pkg/research/artifact.go
- [x] T032 [US1] Implement SDK GetArtifact method in pkg/research/artifact.go
- [x] T033 [US1] Implement SDK RetryFetch method in pkg/research/artifact.go
- [x] T034 [US1] Implement CLI create command in src/cli/create.go
- [x] T035 [US1] Implement CLI get command in src/cli/get.go
- [x] T036 [US1] Implement CLI retry-fetch command in src/cli/retry_fetch.go
- [x] T037 [US1] Add observability spans and logging to artifact creation in src/services/artifact.go

**Checkpoint**: User Story 1 complete - can create and retrieve artifacts with full provenance

---

## Phase 4: User Story 2 - Retrieve and Search Research (Priority: P1)

**Goal**: Enable document authors to find relevant artifacts by keyword, tags, confidence, and filters

**Independent Test**: Create multiple artifacts and verify search returns correct ranked results

### Implementation for User Story 2

- [x] T038 [US2] Initialize Bleve index with field mappings in src/search/index.go
- [x] T039 [US2] Implement index document on artifact creation in src/search/indexer.go
- [x] T040 [US2] Implement SearchService.Search with keyword query in src/services/search.go
- [x] T041 [US2] Implement confidence level filter in src/services/search.go
- [x] T042 [US2] Implement source type filter in src/services/search.go
- [x] T043 [US2] Implement tag filter (AND logic) in src/services/search.go
- [x] T044 [US2] Implement date range filter in src/services/search.go
- [x] T045 [US2] Implement result sorting (relevance, date, title) in src/services/search.go
- [x] T046 [US2] Implement pagination (limit, offset) in src/services/search.go
- [x] T047 [US2] Implement search suggestions for empty results in src/services/search.go
- [x] T048 [US2] Implement SDK Search method in pkg/research/search.go
- [x] T049 [US2] Implement CLI search command with all filter flags in src/cli/search.go
- [x] T050 [US2] Add search metrics (query count, latency) in src/services/search.go

**Checkpoint**: User Stories 1 AND 2 complete - can create artifacts and search them

---

## Phase 5: User Story 3 - Version Research Artifacts (Priority: P2)

**Goal**: Enable version tracking with full history for drift detection

**Independent Test**: Create artifact, update it, verify both versions accessible with diffs

### Implementation for User Story 3

- [x] T051 [US3] Implement version snapshot creation on update in src/services/version.go
- [x] T052 [US3] Implement version storage (versions/N.json) in src/storage/version.go
- [x] T053 [US3] Implement ArtifactService.Update with versioning in src/services/artifact.go
- [x] T054 [US3] Implement VersionService.GetHistory in src/services/version.go
- [x] T055 [US3] Implement VersionService.GetVersion for specific version in src/services/version.go
- [x] T056 [US3] Implement VersionService.Diff between versions in src/services/version.go
- [x] T057 [US3] Implement soft delete with status transition in src/services/artifact.go
- [x] T058 [US3] Update search index on artifact update in src/search/indexer.go
- [x] T059 [US3] Implement SDK UpdateArtifact method in pkg/research/artifact.go
- [x] T060 [US3] Implement SDK DeleteArtifact method in pkg/research/artifact.go
- [x] T061 [US3] Implement SDK GetVersionHistory method in pkg/research/version.go
- [x] T062 [US3] Implement SDK GetVersion method in pkg/research/version.go
- [x] T063 [US3] Implement SDK DiffVersions method in pkg/research/version.go
- [x] T064 [US3] Implement CLI update command in src/cli/update.go
- [x] T065 [US3] Implement CLI delete command in src/cli/delete.go
- [x] T066 [US3] Implement CLI history command in src/cli/history.go
- [x] T067 [US3] Implement CLI diff command in src/cli/diff.go

**Checkpoint**: User Story 3 complete - full version history and diff capability

---

## Phase 6: User Story 4 - Track Research Lineage (Priority: P2)

**Goal**: Enable bidirectional tracking between artifacts and document sections

**Independent Test**: Link artifacts to documents, query in both directions, verify drift flagging

### Implementation for User Story 4

- [x] T068 [US4] Implement link ID generator (lnk-<uuid8>) in src/models/id.go
- [x] T069 [US4] Implement LinkService.LinkToDocument in src/services/link.go
- [x] T070 [US4] Implement link storage (links/index.json) in src/storage/link.go
- [x] T071 [US4] Implement LinkService.UnlinkFromDocument in src/services/link.go
- [x] T072 [US4] Implement LinkService.GetArtifactLinks (where is this used?) in src/services/link.go
- [x] T073 [US4] Implement LinkService.GetDocumentLinks (what supports this?) in src/services/link.go
- [x] T074 [US4] Implement drift flagging when artifact updated in src/services/link.go
- [x] T075 [US4] Surface "source deleted" status for soft-deleted artifacts in src/services/link.go
- [x] T076 [US4] Implement SDK LinkToDocument method in pkg/research/link.go
- [x] T077 [US4] Implement SDK UnlinkFromDocument method in pkg/research/link.go
- [x] T078 [US4] Implement SDK GetArtifactLinks method in pkg/research/link.go
- [x] T079 [US4] Implement SDK GetDocumentLinks method in pkg/research/link.go
- [x] T080 [US4] Implement CLI link command in src/cli/link.go
- [x] T081 [US4] Implement CLI unlink command in src/cli/unlink.go
- [x] T082 [US4] Implement CLI links command (show links) in src/cli/links.go

**Checkpoint**: User Story 4 complete - bidirectional lineage tracking operational

---

## Phase 7: User Story 5 - Export and Import Research (Priority: P3)

**Goal**: Enable sharing research between projects and backup/restore

**Independent Test**: Export artifacts, import into fresh corpus, verify zero data loss

### Implementation for User Story 5

- [x] T083 [US5] Define export archive JSON schema in src/services/export.go
- [x] T084 [US5] Implement ExportService.Export with artifact selection in src/services/export.go
- [x] T085 [US5] Include version history in export (optional) in src/services/export.go
- [x] T086 [US5] Include document links in export (optional) in src/services/export.go
- [x] T087 [US5] Implement ImportService.Import with conflict detection in src/services/import.go
- [x] T088 [US5] Implement conflict resolution policies (skip, overwrite, rename) in src/services/import.go
- [x] T089 [US5] Generate ID mappings for renamed artifacts in src/services/import.go
- [x] T090 [US5] Rebuild search index after import in src/services/import.go
- [x] T091 [US5] Implement SDK Export method in pkg/research/export.go
- [x] T092 [US5] Implement SDK Import method in pkg/research/import.go
- [x] T093 [US5] Implement CLI export command in src/cli/export.go
- [x] T094 [US5] Implement CLI import command with --dry-run in src/cli/import.go

**Checkpoint**: User Story 5 complete - full export/import capability

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [x] T095 [P] Implement corpus info retrieval in src/services/corpus.go
- [x] T096 [P] Implement SDK GetCorpusInfo method in pkg/research/corpus.go
- [x] T097 [P] Implement CLI info command in src/cli/info.go
- [x] T098 [P] Generate shell completions (bash, zsh, fish) in src/cli/completion.go
- [x] T099 [P] Create AI agent tool definitions in tools/agent/research-tools.json
- [x] T100 [P] Add error types and codes matching CLI exit codes in pkg/research/errors.go
- [x] T101 Validate all CLI commands against contracts/cli-interface.md
- [x] T102 Validate SDK against contracts/sdk-interface.md
- [x] T103 Run quickstart.md scenarios end-to-end
- [x] T104 Performance validation: search <2s for 10K artifacts
- [x] T105 Build cross-platform binaries (linux, darwin, windows)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Story 1 (Phase 3)**: Depends on Foundational - MVP milestone
- **User Story 2 (Phase 4)**: Depends on Foundational + integrates with US1 for indexing
- **User Story 3 (Phase 5)**: Depends on Foundational + US1 (needs artifacts to version)
- **User Story 4 (Phase 6)**: Depends on Foundational + US1 (needs artifacts to link)
- **User Story 5 (Phase 7)**: Depends on Foundational + US1 (needs artifacts to export)
- **Polish (Phase 8)**: Depends on all user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational - No dependencies on other stories
- **User Story 2 (P1)**: Can start after Foundational - Integrates with US1 for index updates
- **User Story 3 (P2)**: Can start after Foundational - Uses US1 artifacts
- **User Story 4 (P2)**: Can start after Foundational - Uses US1 artifacts
- **User Story 5 (P3)**: Can start after Foundational - Uses US1 artifacts

### Within Each User Story

- Service layer before SDK wrapper
- SDK wrapper before CLI commands
- Core implementation before observability additions

### Parallel Opportunities

- T003, T004, T005 (Setup phase)
- T006-T011 (All enum/model definitions)
- T016, T017, T018 (Observability setup)
- T038-T047 (Search implementation tasks - after index setup)
- T076-T082 (Lineage SDK/CLI - after service layer)

---

## Parallel Example: Phase 2 Foundation

```bash
# Launch all model definitions together:
Task: "Define enum types in src/models/enums.go"
Task: "Define Artifact struct in src/models/artifact.go"
Task: "Define ArtifactVersion struct in src/models/version.go"
Task: "Define SourceReference struct in src/models/source.go"
Task: "Define DocumentLink struct in src/models/link.go"
Task: "Define ResearchCorpus struct in src/models/corpus.go"

# Launch observability setup together:
Task: "Setup slog structured logging in src/observability/logging.go"
Task: "Setup OpenTelemetry tracing in src/observability/tracing.go"
Task: "Setup OpenTelemetry metrics in src/observability/metrics.go"
```

---

## Parallel Example: User Story 1

```bash
# After ArtifactService.Create is done, launch SDK and CLI in parallel:
Task: "Implement SDK CreateArtifact method in pkg/research/artifact.go"
Task: "Implement CLI create command in src/cli/create.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL - blocks all stories)
3. Complete Phase 3: User Story 1 (Create Research Artifact)
4. **STOP and VALIDATE**: Can create and retrieve artifacts with provenance
5. Demo/release MVP

### Incremental Delivery

1. Setup + Foundational → Foundation ready
2. Add User Story 1 → Create/retrieve works → **MVP Release**
3. Add User Story 2 → Search works → Search capability release
4. Add User Story 3 → Versioning works → Version history release
5. Add User Story 4 → Lineage works → Drift detection ready
6. Add User Story 5 → Export/import works → Team collaboration release
7. Polish → Production ready

### Parallel Team Strategy

With multiple developers after Foundational phase:
- Developer A: User Story 1 (Create) + User Story 2 (Search)
- Developer B: User Story 3 (Version) + User Story 5 (Export/Import)
- Developer C: User Story 4 (Lineage) + Polish

---

## Notes

- [P] tasks = different files, no dependencies on incomplete tasks
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Tests not included - add TDD tasks if desired
- AI agent tools (T099) can be parallelized with CLI work
