# Tasks: PR/FAQ Workflow

**Input**: Design documents from `/specs/004-prfaq-workflow/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/

**Tests**: Not explicitly requested in spec - test tasks omitted. Add test tasks if TDD approach desired.

**Organization**: Tasks grouped by user story to enable independent implementation and testing.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story (US1-US5)
- Paths follow single project structure from plan.md

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and workflow-specific structure

- [ ] T001 Create workflow directory structure: `src/services/workflow/`, `src/services/citation/`, `src/cli/workflow/`, `pkg/prfaq/`
- [ ] T002 [P] Add new ID generator functions to `src/models/id.go` (GeneratePromptID, GenerateSessionID, GeneratePRFAQID, GenerateClaimID, GenerateCitationID, GenerateFAQID)
- [ ] T003 [P] Add new enum types to `src/models/enums.go` (WorkflowStage, PRFAQSection, ClaimVerification)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core models and storage that ALL user stories depend on

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [ ] T004 Create WritingPrompt model with validation in `src/models/prompt.go`
- [ ] T005 [P] Create WorkflowSession model with validation in `src/models/workflow.go`
- [ ] T006 [P] Create WorkflowError model in `src/models/workflow.go`
- [ ] T007 [P] Create PRFAQDocument model with validation in `src/models/prfaq.go`
- [ ] T008 [P] Create SectionContent model in `src/models/prfaq.go`
- [ ] T009 [P] Create Claim model with validation in `src/models/prfaq.go`
- [ ] T010 [P] Create FAQEntry model in `src/models/prfaq.go`
- [ ] T011 [P] Create Citation model with validation in `src/models/citation.go`
- [ ] T012 Create storage layer for prompts in `src/storage/prompt_store.go` (CRUD for `.docforge/prompts/`)
- [ ] T013 [P] Create storage layer for sessions in `src/storage/session_store.go` (CRUD for `.docforge/sessions/`)
- [ ] T014 [P] Create storage layer for documents in `src/storage/document_store.go` (CRUD for `.docforge/documents/`)

**Checkpoint**: Foundation ready - all models and storage in place

---

## Phase 3: User Story 1 - Generate PR/FAQ from Writing Prompt (Priority: P1) 🎯 MVP

**Goal**: Transform a writing prompt into a complete PR/FAQ document with all required sections

**Independent Test**: Run `docforge-research prfaq start "<prompt>"` and verify a complete document is generated with headline, subheadline, summary, problem, solution, customer quote, CTA, and at least 3 FAQs

### Implementation for User Story 1

- [ ] T015 [US1] Implement PromptAnalyzer interface in `src/services/workflow/analyzer.go` (FR-002: identify research topics)
- [ ] T016 [US1] Implement LLM-based prompt analysis using existing `src/llm/client.go`
- [ ] T016a [US1] Implement audience inference in `src/services/workflow/analyzer.go` (FR-016: extract or default to "internal stakeholders")
- [ ] T017 [US1] Implement DocumentBuilder interface in `src/services/workflow/builder.go` (FR-005, FR-006: generate PR/FAQ sections calibrated to target audience)
- [ ] T018 [US1] Implement section generation for each PRFAQSection type (headline, subheadline, summary, problem, solution, quote, CTA)
- [ ] T019 [US1] Implement FAQGenerator in `src/services/workflow/builder.go` (FR-013: generate at least 3 FAQs)
- [ ] T020 [US1] Implement ClaimExtractor interface in `src/services/workflow/claims.go` (shared by US1 claim identification and US4 citation matching)
- [ ] T021 [US1] Implement unverified claim marking per FR-015 in `src/services/workflow/claims.go`
- [ ] T022 [US1] Implement WorkflowService.Start in `src/services/workflow/workflow.go` (orchestrate full workflow)
- [ ] T023 [US1] Implement WorkflowService.GetDocument in `src/services/workflow/workflow.go`
- [ ] T024 [US1] Implement prompt validation (min 50 chars) per FR-001
- [ ] T025 [US1] Add CLI command `prfaq start` in `src/cli/workflow/start.go`
- [ ] T026 [US1] Add CLI command `prfaq get` in `src/cli/workflow/get.go`
- [ ] T027 [US1] Add JSON output format support for CLI commands per VII. Multi-Interface Accessibility
- [ ] T028 [US1] Implement document markdown rendering for CLI output
- [ ] T029 [US1] Add SDK wrapper in `pkg/prfaq/workflow.go` (Start, GetDocument methods)

**Checkpoint**: User Story 1 complete - basic PR/FAQ generation works end-to-end

---

## Phase 4: User Story 2 - Automatic Research Generation (Priority: P1)

**Goal**: Automatically identify topics, execute web searches, and create research artifacts

**Independent Test**: Given a prompt about "AI-powered customer service", verify at least 5 research artifacts are created with titles, content, source URLs, and confidence levels

### Implementation for User Story 2

- [ ] T030 [US2] Create ResearchTopic model in `src/models/workflow.go`
- [ ] T031 [US2] Implement WebSearcher interface in `src/services/workflow/search.go` (web search integration)
- [ ] T032 [US2] Implement ContentSynthesizer interface in `src/services/workflow/synthesizer.go` (LLM synthesis)
- [ ] T033 [US2] Implement ResearchGenerator.Generate in `src/services/workflow/researcher.go` (FR-003: auto-generate artifacts)
- [ ] T034 [US2] Implement ResearchGenerator.GenerateForQuery for single-query research
- [ ] T035 [US2] Integrate research generation into WorkflowService.Start workflow stages
- [ ] T036 [US2] Store generated artifacts using existing `src/services/artifact.go` service
- [ ] T037 [US2] Index generated artifacts in Bleve using existing `src/search/` infrastructure
- [ ] T038 [US2] Handle failed queries gracefully - track in FailedQueries and continue workflow
- [ ] T038a [US2] Implement conflict detection when multiple search results contradict in `src/services/workflow/synthesizer.go` (FR-017)
- [ ] T038b [US2] Implement retry with exponential backoff for web search failures in `src/services/workflow/search.go` (FR-018)
- [ ] T039 [US2] Add research statistics to workflow output (total queries, successful, artifacts created)
- [ ] T040 [US2] Add SDK method for research generation in `pkg/prfaq/workflow.go`

**Checkpoint**: User Story 2 complete - research generation integrated into workflow

---

## Phase 5: User Story 3 - Research Quality Scoring (Priority: P2)

**Goal**: Score each research artifact for quality (0.0-1.0) using existing 003-artifact-quality-score feature

**Independent Test**: After research artifacts are generated, each has a quality score between 0.0 and 1.0 with explanation text

### Implementation for User Story 3

- [ ] T041 [US3] Integrate existing quality scoring from `src/services/quality/` into workflow
- [ ] T042 [US3] Add quality scoring stage to WorkflowService (WorkflowStageResearchScore)
- [ ] T043 [US3] Implement automatic quality assessment for generated artifacts using LLM
- [ ] T044 [US3] Store quality scores using existing `ArtifactQualityData` infrastructure
- [ ] T045 [US3] Add score interpretation text using existing `GetInterpretation()` function
- [ ] T046 [US3] Add CLI command to view artifact quality scores in `src/cli/workflow/artifacts.go`
- [ ] T046a [US3] Add CLI command `prfaq artifacts [session-id]` to list and view full artifact content in `src/cli/workflow/artifacts.go` (FR-010)
- [ ] T047 [US3] Add SDK method to retrieve quality scores in `pkg/prfaq/workflow.go`

**Checkpoint**: User Story 3 complete - quality scores assigned to all research artifacts

---

## Phase 6: User Story 4 - Citations Page Generation (Priority: P2)

**Goal**: Generate a citations page linking document claims to research artifacts with quality scores

**Independent Test**: Completed PR/FAQ includes citations section with artifact IDs, titles, source URLs, quality scores, and sections where cited

### Implementation for User Story 4

- [ ] T048 [US4] Implement ClaimMatcher interface in `src/services/citation/matcher.go` (uses ClaimExtractor from T020 to link claims to artifacts)
- [ ] T049 [US4] Implement semantic matching between claims and artifact content using LLM
- [ ] T050 [US4] Implement CitationGenerator.Generate in `src/services/citation/generator.go` (FR-007, FR-008)
- [ ] T051 [US4] Implement CitationGenerator.FormatCitationsPage for markdown output
- [ ] T052 [US4] Track which sections cite each artifact (Citation.Sections field)
- [ ] T053 [US4] Include quality scores in citations from US3 integration
- [ ] T054 [US4] Add citation generation stage to WorkflowService (WorkflowStageCitationGen)
- [ ] T055 [US4] Create document links using existing `src/services/link.go` service for artifact-document relationships
- [ ] T055a [US4] Verify drift detection works for PR/FAQ documents via existing 002-document-agents infrastructure
- [ ] T055b [US4] Add CLI command `prfaq check [session-id]` to report drift status for cited research in `src/cli/workflow/check.go`
- [ ] T056 [US4] Add SDK methods for citation access in `pkg/prfaq/citations.go`

**Checkpoint**: User Story 4 complete - citations page generated with full attribution

---

## Phase 7: User Story 5 - Workflow Progress Tracking (Priority: P3)

**Goal**: Display workflow progress with current stage and completion percentage

**Independent Test**: During workflow execution, `prfaq status` shows current stage (prompt_analysis, research_gather, etc.) and progress percentage (0-100%)

### Implementation for User Story 5

- [ ] T057 [US5] Implement WorkflowService.GetStatus in `src/services/workflow/workflow.go` (FR-009)
- [ ] T058 [US5] Add progress calculation based on workflow stage
- [ ] T059 [US5] Add CLI command `prfaq status` in `src/cli/workflow/status.go`
- [ ] T060 [US5] Implement streaming progress callback for CLI output
- [ ] T061 [US5] Add error display with suggested actions per acceptance scenario 3
- [ ] T062 [US5] Implement WorkflowService.Cancel for stopping in-progress workflows
- [ ] T063 [US5] Add CLI command `prfaq list` in `src/cli/workflow/list.go` (list all sessions)
- [ ] T064 [US5] Add SDK progress callback support in `pkg/prfaq/workflow.go`

**Checkpoint**: User Story 5 complete - full progress tracking and session management

---

## Phase 8: Section Regeneration (FR-014 Enhancement)

**Goal**: Allow regenerating individual sections without restarting the entire workflow

**Independent Test**: After workflow completes, `prfaq regenerate --section solution` regenerates only the solution section

### Implementation

- [ ] T065 Implement WorkflowService.RegenerateSection in `src/services/workflow/workflow.go`
- [ ] T066 Implement DocumentBuilder.BuildSection for single-section regeneration
- [ ] T067 Mark regenerated sections with `Regenerated: true` flag
- [ ] T068 Add CLI command `prfaq regenerate` in `src/cli/workflow/regenerate.go`
- [ ] T069 Add SDK regeneration method in `pkg/prfaq/workflow.go`

**Checkpoint**: Section regeneration functional

---

## Phase 9: Polish & Cross-Cutting Concerns

**Purpose**: Error handling, documentation, and final integration

- [ ] T070 [P] Implement graceful error handling per FR-012 across all services
- [ ] T071 [P] Add OpenTelemetry tracing to workflow stages with duration metrics per SC-001 using existing `src/observability/`
- [ ] T071a [P] Add workflow timeout handling (10 minute max per SC-001) with graceful cancellation in `src/services/workflow/workflow.go`
- [ ] T072 [P] Add slog structured logging to workflow operations
- [ ] T073 Register all `prfaq` CLI commands in main command tree (`src/cli/root.go`)
- [ ] T074 [P] Create AI agent tool definitions in `src/agents/prfaq/agent.go`
- [ ] T075 [P] Add SDK package documentation in `pkg/prfaq/doc.go`
- [ ] T076 Run quickstart.md validation - verify all CLI examples work
- [ ] T077 Verify all acceptance scenarios pass for each user story, including FR-011 persistence verification (restart CLI and confirm sessions/artifacts/documents are retrievable)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - start immediately
- **Foundational (Phase 2)**: Depends on Setup - BLOCKS all user stories
- **US1 (Phase 3)**: Depends on Foundational - Core workflow
- **US2 (Phase 4)**: Depends on Foundational - Can parallel with US1 for models, integrates with US1 workflow
- **US3 (Phase 5)**: Depends on US2 (needs artifacts to score)
- **US4 (Phase 6)**: Depends on US1 (needs document) and US3 (needs scores)
- **US5 (Phase 7)**: Depends on Foundational only - can parallel with US1-US4
- **Regeneration (Phase 8)**: Depends on US1
- **Polish (Phase 9)**: Depends on all user stories

### User Story Dependencies

```text
Foundational (Phase 2)
       │
       ├──────────────────────────┬──────────────────────────┐
       │                          │                          │
       ▼                          ▼                          ▼
    US1 (P1)                   US2 (P1)                   US5 (P3)
  Document Gen              Research Gen               Progress Track
       │                          │
       │                          ▼
       │                       US3 (P2)
       │                    Quality Scoring
       │                          │
       └──────────────────────────┤
                                  ▼
                               US4 (P2)
                            Citations Gen
```

### Parallel Opportunities

**Phase 1 (Setup):**
```bash
# All setup tasks can run in parallel:
T002: "Add ID generators to src/models/id.go"
T003: "Add enum types to src/models/enums.go"
```

**Phase 2 (Foundational):**
```bash
# All model tasks can run in parallel after T004:
T005: "Create WorkflowSession model"
T006: "Create WorkflowError model"
T007: "Create PRFAQDocument model"
T008: "Create SectionContent model"
T009: "Create Claim model"
T010: "Create FAQEntry model"
T011: "Create Citation model"

# All storage tasks can run in parallel:
T012: "Create prompt_store.go"
T013: "Create session_store.go"
T014: "Create document_store.go"
```

**Cross-Story Parallelism:**
- US5 (Progress Tracking) can be developed entirely in parallel with US1-US4
- US1 and US2 can have models developed in parallel, then integrate

---

## Implementation Strategy

### MVP First (User Stories 1 + 2 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL)
3. Complete Phase 3: User Story 1 (Document Generation)
4. Complete Phase 4: User Story 2 (Research Generation)
5. **STOP and VALIDATE**: Test end-to-end workflow with real prompt
6. Deploy/demo basic PR/FAQ generation

### Incremental Delivery

1. Setup + Foundational → Infrastructure ready
2. US1 → Basic document structure (no research yet)
3. US2 → Full research-backed documents (MVP!)
4. US3 → Quality scores visible
5. US4 → Citations page complete
6. US5 → Progress tracking for better UX
7. Regeneration → Section editing capability

### Suggested MVP Scope

**Minimum Viable Product = US1 + US2 (Phases 1-4)**

This delivers:
- Writing prompt input (FR-001)
- Research generation (FR-002, FR-003)
- PR/FAQ document output (FR-005, FR-006, FR-013)
- Basic claim tracking (FR-007)
- CLI interface (`prfaq start`, `prfaq get`)

Deferred to post-MVP:
- Quality scoring (US3)
- Citations page (US4)
- Progress tracking (US5)
- Section regeneration (FR-014)

---

## Summary

| Phase | User Story | Priority | Task Count | Parallelizable |
|-------|------------|----------|------------|----------------|
| 1 | Setup | - | 3 | 2 |
| 2 | Foundational | - | 11 | 10 |
| 3 | US1: Document Gen | P1 | 16 | 0 |
| 4 | US2: Research Gen | P1 | 13 | 0 |
| 5 | US3: Quality Scoring | P2 | 8 | 0 |
| 6 | US4: Citations | P2 | 11 | 0 |
| 7 | US5: Progress | P3 | 8 | 0 |
| 8 | Regeneration | - | 5 | 0 |
| 9 | Polish | - | 9 | 6 |
| **Total** | | | **84** | **18** |

---

## Notes

- [P] tasks = different files, safe to parallelize
- [USn] label maps task to user story for traceability
- Each user story can be tested independently after completion
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Models use existing patterns from 001-research-library (ID validation, timestamps)
- Quality scoring integrates with existing 003-artifact-quality-score feature
