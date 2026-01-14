# Tasks: Artifact Quality Score

**Input**: Design documents from `/specs/003-artifact-quality-score/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure for quality scoring feature

- [x] T001 Verify Go 1.24+ environment and existing project dependencies
- [x] T002 [P] Create quality score directory structure in src/models/, src/storage/, src/services/, src/cli/

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**CRITICAL**: No user story work can begin until this phase is complete

- [x] T003 Create QualityScore model in src/models/quality_score.go (fields: Value, Assessor, Timestamp)
- [x] T004 Create QualityHistoryEntry model in src/models/quality_score.go (fields: PreviousScore, NewScore, Reason, Assessor, Timestamp)
- [x] T005 Create ArtifactQualityData container model in src/models/quality_score.go (fields: ArtifactID, CurrentScore, History)
- [x] T006 Implement validation functions for quality score (0.0-1.0 range, 4 decimal precision) in src/models/quality_score.go
- [x] T007 Create FileQualityScoreStore interface and implementation in src/storage/quality_score.go
- [x] T008 Implement quality.json file read/write operations in src/storage/quality_score.go (path: .docforge/artifacts/{id}/quality.json)
- [x] T009 Create QualityScoreService in src/services/quality_score.go with core business logic

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - Assign Quality Score to Artifact (Priority: P1)

**Goal**: Users can assign a quality score (0.0-1.0) to any research artifact

**Independent Test**: Create an artifact, assign a quality score, verify score is stored and retrievable

### Implementation for User Story 1

- [x] T010 [US1] Implement SetQualityScore method in src/services/quality_score.go
- [x] T011 [US1] Implement GetQualityScore method in src/services/quality_score.go
- [x] T012 [US1] Add ErrInvalidScore and ErrArtifactNotFound error types in src/models/quality_score.go
- [x] T013 [US1] Create `dfr quality set` CLI command in src/cli/quality.go with arguments (artifact-id, score)
- [x] T014 [US1] Create `dfr quality show` CLI command in src/cli/quality.go with text and JSON output formats
- [x] T015 [US1] Implement score interpretation display logic (0.0-0.1 = false, 0.9-1.0 = certain, etc.)
- [x] T016 [US1] Add slog logging for quality score set/get operations
- [x] T017 [US1] Implement SDK SetQualityScore and GetQualityScore methods in pkg/research/quality.go
- [x] T018 [US1] Add SetQualityScoreInput and SetQualityScoreResult types to pkg/research/quality.go

**Checkpoint**: User Story 1 fully functional - can assign and retrieve quality scores

---

## Phase 4: User Story 2 - Update Quality Score with Reason (Priority: P1)

**Goal**: Users can update quality scores with optional reasons, creating audit trail

**Independent Test**: Update an existing quality score with reason, verify both score and reason are recorded

### Implementation for User Story 2

- [x] T019 [US2] Extend SetQualityScore to handle reason parameter in src/services/quality_score.go
- [x] T020 [US2] Implement history append logic when score is updated in src/storage/quality_score.go
- [x] T021 [US2] Add --reason and --assessor flags to `dfr quality set` command in src/cli/quality.go
- [x] T022 [US2] Display previous score in CLI output when updating in src/cli/quality.go
- [x] T023 [US2] Ensure SDK SetQualityScoreInput supports Reason and Assessor fields

**Checkpoint**: User Story 2 fully functional - can update scores with reasons

---

## Phase 5: User Story 3 - View Quality Score History (Priority: P2)

**Goal**: Users can view the complete history of quality score changes for an artifact

**Independent Test**: Make multiple score changes to an artifact, view complete history with timestamps and reasons

### Implementation for User Story 3

- [x] T024 [US3] Implement GetQualityHistory method in src/services/quality_score.go
- [x] T025 [US3] Create `dfr quality history` CLI command in src/cli/quality.go
- [x] T026 [US3] Add --limit flag for history command in src/cli/quality.go
- [x] T027 [US3] Implement text and JSON output formats for history in src/cli/quality.go
- [x] T028 [US3] Add ErrQualityNotAssessed error type for artifacts without history
- [x] T029 [US3] Implement SDK GetQualityHistory method in pkg/research/quality.go
- [x] T030 [US3] Add QualityHistory and QualityHistoryEntry types to pkg/research/quality.go

**Checkpoint**: User Story 3 fully functional - can view complete quality score history

---

## Phase 6: User Story 4 - Filter Artifacts by Quality Score (Priority: P2)

**Goal**: Users can search/filter artifacts by quality score range

**Independent Test**: Create artifacts with various scores, filter by quality range, verify correct results

### Implementation for User Story 4

- [x] T031 [US4] Extend Bleve index mapping to include qualityScore field in src/search/indexer.go
- [x] T032 [US4] Add qualityAssessor and qualityTimestamp fields to index mapping
- [x] T033 [US4] Implement index update when quality score is set in src/services/quality_score.go
- [x] T034 [US4] Add --quality-min and --quality-max flags to `dfr search` command in src/cli/search.go
- [x] T035 [US4] Add --include-unassessed flag to search command
- [x] T036 [US4] Implement quality range query construction for Bleve in src/services/search.go
- [x] T037 [US4] Add QualityMin/QualityMax fields to SearchInput in pkg/research/search.go
- [x] T038 [US4] Extend SearchOptions in services to support Quality filter fields

**Checkpoint**: User Story 4 fully functional - can filter artifacts by quality score

---

## Phase 7: User Story 5 - Quality Score in Reports (Priority: P3)

**Goal**: Quality scores appear in coverage and consistency reports

**Independent Test**: Run coverage report on document with linked artifacts that have quality scores

### Implementation for User Story 5

- [x] T039 [US5] Extend coverage report to include quality scores for linked artifacts in src/services/ (existing report file)
- [x] T040 [US5] Display "not assessed" for artifacts without quality scores in reports
- [x] T041 [US5] Extend consistency report to include quality scores in src/services/ (existing report file)
- [x] T042 [US5] Update report CLI output formatting to show quality scores

**Checkpoint**: User Story 5 fully functional - reports include quality scores

---

## Phase 8: Agent Tools & Polish

**Purpose**: AI agent integration and cross-cutting concerns

- [x] T043 [P] Create set_quality_score tool definition in tools/agent/quality-tools.json
- [x] T044 [P] Create get_quality_score tool definition in tools/agent/quality-tools.json
- [x] T045 [P] Create get_quality_history tool definition in tools/agent/quality-tools.json
- [x] T046 [P] Create search_by_quality tool definition in tools/agent/quality-tools.json
- [x] T047 [P] Create get_quality_summary tool definition in tools/agent/quality-tools.json
- [x] T048 Register quality CLI commands with root command in src/cli/root.go
- [x] T049 Add OpenTelemetry tracing to quality score operations
- [x] T050 Run quickstart.md validation - verify all examples work
- [x] T051 Code cleanup and ensure consistent error messages per cli-interface.md

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3-7)**: All depend on Foundational phase completion
  - US1 (Phase 3) and US2 (Phase 4) are P1 priority - complete first
  - US3 (Phase 5) and US4 (Phase 6) are P2 priority - can run in parallel after US1/US2
  - US5 (Phase 7) is P3 priority - depends on US1 completion for score data
- **Polish (Phase 8)**: Depends on all user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational - No dependencies on other stories
- **User Story 2 (P1)**: Depends on US1 (extends SetQualityScore functionality)
- **User Story 3 (P2)**: Can start after Foundational - Uses history from US1/US2 but independently testable
- **User Story 4 (P2)**: Can start after Foundational - Integrates with existing search
- **User Story 5 (P3)**: Depends on US1 completion for score data availability

### Within Each User Story

- Models before services
- Services before CLI commands
- CLI commands before SDK methods
- Core implementation before integration
- Story complete before moving to next priority

### Parallel Opportunities

- T001 and T002 can run in parallel (Phase 1)
- T043-T047 in Phase 8 can all run in parallel (different tools)
- US3 (Phase 5) and US4 (Phase 6) can run in parallel after US1/US2 complete

---

## Implementation Strategy

### MVP First (User Stories 1 + 2)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL - blocks all stories)
3. Complete Phase 3: User Story 1 (assign quality scores)
4. Complete Phase 4: User Story 2 (update with reasons)
5. **STOP and VALIDATE**: Test score assignment and updates independently
6. Deploy/demo if ready - basic quality scoring is functional

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 + 2 → Test independently → MVP ready
3. Add User Story 3 → Test history independently → Audit trail ready
4. Add User Story 4 → Test filtering independently → Discovery ready
5. Add User Story 5 → Test reports independently → Full integration ready
6. Add Phase 8 → Agent tools and polish → Feature complete

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Quality scores stored in `.docforge/artifacts/{artifact-id}/quality.json`
- Score precision: 4 decimal places
- Score range: 0.0 (verified false) to 1.0 (apodictically certain)
- History retention: indefinite (never deleted)
- Concurrency model: last-write-wins by timestamp
