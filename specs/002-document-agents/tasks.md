# Tasks: Document Monitoring Agents

**Input**: Design documents from `/specs/002-document-agents/`
**Prerequisites**: plan.md, spec.md, data-model.md, contracts/

**Tests**: Tests are NOT explicitly requested in the specification. Test tasks are omitted. Add them if TDD is desired.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story?] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

Based on plan.md structure:
- Source: `src/` (models, storage, services, cli, parser, style, llm, agents)
- Public SDK: `pkg/agents/`
- Agent tools: `tools/agent/`
- Tests: `tests/` (unit, integration, contract)

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and new package structure

- [x] T001 Add goldmark dependency to go.mod for markdown parsing
- [x] T002 [P] Create src/parser/ package directory structure
- [x] T003 [P] Create src/style/ package directory structure
- [x] T004 [P] Create src/llm/ package directory structure
- [x] T005 [P] Create src/agents/ package directory structure
- [x] T006 [P] Create pkg/agents/ public SDK package directory
- [x] T007 [P] Create .docforge/style/ directory structure for style configs
- [x] T008 [P] Create .docforge/drift/ directory structure for drift records
- [x] T009 [P] Create .docforge/reports/ directory structure for reports

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

### Models (Shared Entities)

- [x] T010 [P] Define Severity and RuleCategory enum types in src/models/enums.go
- [x] T011 [P] Define ConsistencyStatus and IssueType enums in src/models/enums.go
- [x] T012 [P] Define CoverageSource enum in src/models/enums.go
- [x] T013 [P] Define StyleRule struct in src/models/style_rule.go
- [x] T014 [P] Define StyleConfiguration struct with validation in src/models/style_config.go
- [x] T015 [P] Define StyleViolation struct in src/models/style_violation.go
- [x] T016 [P] Define ConsistencyIssue struct in src/models/consistency_issue.go
- [x] T017 [P] Define SectionConsistency struct in src/models/section_consistency.go
- [x] T018 [P] Define ConsistencyReport struct in src/models/consistency_report.go
- [x] T019 [P] Define DriftRecord struct in src/models/drift_record.go
- [x] T020 [P] Define SectionCoverage struct in src/models/section_coverage.go
- [x] T021 [P] Define CoverageReport struct in src/models/coverage_report.go

### Markdown Parser (Shared by All User Stories)

- [x] T022 Implement markdown parser with goldmark in src/parser/parser.go
- [x] T023 Implement section extraction from AST in src/parser/sections.go
- [x] T024 Implement best-effort parsing with error recovery in src/parser/parser.go
- [x] T025 Implement document structure analysis (headings, paragraphs, lists, code blocks) in src/parser/elements.go

### Storage Infrastructure

- [x] T026 Implement style config storage (YAML read/write) in src/storage/style_config.go
- [x] T027 Implement drift records storage in src/storage/drift.go
- [x] T028 Implement report storage (consistency, coverage) in src/storage/reports.go
- [x] T029 Implement directory initialization for new paths in src/storage/dirs.go

### SDK Client Interface

- [x] T030 Define agents Client interface in pkg/agents/client.go
- [x] T031 Implement NewClient constructor with options in pkg/agents/client.go

**Checkpoint**: Foundation ready - user story implementation can now begin

---

## Phase 3: User Story 1 - Validate Document Style (Priority: P1) 🎯 MVP

**Goal**: Enable document authors to validate documents against style guidelines and receive violation reports with suggestions

**Independent Test**: Create a style config and run `dfr validate` against any markdown document, verify violation list with suggestions

### Implementation for User Story 1

- [x] T032 [US1] Implement StyleRule interface and rule registry in src/style/registry.go
- [x] T033 [US1] Implement heading-hierarchy rule in src/style/rules/heading_hierarchy.go
- [x] T034 [US1] Implement broken-links rule in src/style/rules/broken_links.go
- [x] T035 [US1] Implement list-formatting rule in src/style/rules/list_formatting.go
- [x] T036 [US1] Implement code-block-language rule in src/style/rules/code_block_language.go
- [x] T037 [US1] Implement max-line-length rule in src/style/rules/max_line_length.go
- [x] T038 [US1] Implement terminology-consistency rule in src/style/rules/terminology.go
- [x] T039 [US1] Implement passive-voice rule in src/style/rules/passive_voice.go
- [x] T040 [US1] Implement sentence-length rule in src/style/rules/sentence_length.go
- [x] T041 [US1] Create default style configuration YAML in src/style/default.yaml
- [x] T042 [US1] Implement StyleService.Validate in src/services/style.go
- [x] T043 [US1] Implement suggestion generation for each rule type in src/style/suggestions.go
- [x] T044 [US1] Implement auto-fix for max-line-length violations in src/style/autofix.go
- [x] T045 [US1] Implement auto-fix for list-formatting violations in src/style/autofix.go
- [x] T046 [US1] Implement auto-fix for code-block-language violations in src/style/autofix.go
- [x] T047 [US1] Implement StyleService.AutoFix in src/services/style.go
- [x] T048 [US1] Implement SDK ValidateDocument method in pkg/agents/style.go
- [x] T049 [US1] Implement SDK AutoFixDocument method in pkg/agents/style.go
- [x] T050 [US1] Implement CLI validate command in src/cli/validate.go
- [x] T051 [US1] Add --fix flag to validate command in src/cli/validate.go
- [x] T052 [US1] Add observability spans and logging to style validation in src/services/style.go

**Checkpoint**: User Story 1 complete - can validate documents and auto-fix violations

---

## Phase 4: User Story 2 - Check Research Consistency (Priority: P1)

**Goal**: Enable document authors to verify document sections are consistent with linked research using LLM analysis

**Independent Test**: Link research artifacts to document sections, run `dfr consistency`, verify consistency report with issues

### LLM Provider Infrastructure

- [x] T053 [US2] Define LLMProvider interface in src/llm/provider.go
- [x] T054 [US2] Implement LLM configuration loading in src/llm/config.go
- [x] T055 [US2] Implement Anthropic provider in src/llm/anthropic.go
- [x] T056 [US2] Implement OpenAI provider in src/llm/openai.go
- [x] T057 [US2] Implement rate limiting and retry logic in src/llm/retry.go
- [x] T058 [US2] Implement error handling for LLM API failures in src/llm/errors.go

### Implementation for User Story 2

- [x] T059 [US2] Implement document-to-research comparison prompt in src/services/consistency.go
- [x] T060 [US2] Implement ConsistencyService.Check in src/services/consistency.go
- [x] T061 [US2] Implement section-by-section analysis in src/services/consistency.go
- [x] T062 [US2] Implement consistency scoring algorithm in src/services/consistency.go
- [x] T063 [US2] Implement issue detection (contradiction, outdated, unsupported, conflict) in src/services/consistency.go
- [x] T064 [US2] Implement excerpt extraction for issue reporting in src/services/consistency.go
- [x] T065 [US2] Implement uncovered section warning in src/services/consistency.go
- [x] T066 [US2] Implement consistency report generation and storage in src/services/consistency.go
- [x] T067 [US2] Implement SDK CheckConsistency method in pkg/agents/consistency.go
- [x] T068 [US2] Implement CLI consistency command in src/cli/consistency.go
- [x] T069 [US2] Add observability spans and logging to consistency checking in src/services/consistency.go

**Checkpoint**: User Stories 1 AND 2 complete - can validate style and check research consistency

---

## Phase 5: User Story 3 - Detect Research Drift (Priority: P2)

**Goal**: Enable document authors to be notified when linked research artifacts are updated

**Independent Test**: Update a research artifact, run `dfr drift`, verify affected documents are flagged

### Implementation for User Story 3

- [x] T070 [US3] Implement drift detection on artifact update in src/services/drift.go
- [x] T071 [US3] Implement DriftService.DetectDrift in src/services/drift.go
- [x] T072 [US3] Implement drift record creation and storage in src/services/drift.go
- [x] T073 [US3] Implement DriftService.GetStatus (query drift records) in src/services/drift.go
- [x] T074 [US3] Implement DriftService.Acknowledge in src/services/drift.go
- [x] T075 [US3] Implement drift age calculation in src/services/drift.go
- [x] T076 [US3] Integrate drift detection with research library update hooks in src/services/drift.go
- [x] T077 [US3] Implement SDK GetDriftStatus method in pkg/agents/drift.go
- [x] T078 [US3] Implement SDK AcknowledgeDrift method in pkg/agents/drift.go
- [x] T079 [US3] Implement CLI drift command in src/cli/drift.go
- [x] T080 [US3] Add --acknowledge flag to drift command in src/cli/drift.go
- [x] T081 [US3] Add observability spans and logging to drift detection in src/services/drift.go

**Checkpoint**: User Story 3 complete - drift detection operational

---

## Phase 6: User Story 4 - Report Research Coverage (Priority: P2)

**Goal**: Enable document authors to see a coverage report showing research-backed sections

**Independent Test**: Run `dfr coverage` on any document, verify section-by-section coverage breakdown

### Implementation for User Story 4

- [x] T082 [US4] Implement section tree traversal for coverage analysis in src/services/coverage.go
- [x] T083 [US4] Implement coverage percentage calculation in src/services/coverage.go
- [x] T084 [US4] Implement parent-to-child coverage inheritance in src/services/coverage.go
- [x] T085 [US4] Implement uncovered section identification in src/services/coverage.go
- [x] T086 [US4] Implement threshold checking and warnings in src/services/coverage.go
- [x] T087 [US4] Implement CoverageService.GenerateReport in src/services/coverage.go
- [x] T088 [US4] Implement coverage report storage in src/services/coverage.go
- [x] T089 [US4] Implement SDK GetCoverageReport method in pkg/agents/coverage.go
- [x] T090 [US4] Implement CLI coverage command in src/cli/coverage.go
- [x] T091 [US4] Add observability spans and logging to coverage reporting in src/services/coverage.go

**Checkpoint**: User Story 4 complete - coverage reporting operational

---

## Phase 7: User Story 5 - Configure Style Guidelines (Priority: P3)

**Goal**: Enable documentation leads to define and manage custom style guidelines

**Independent Test**: Create custom style config with `dfr style init`, apply it with `dfr validate --config`

### Implementation for User Story 5

- [x] T092 [US5] Implement style config validation in src/services/style_config.go
- [x] T093 [US5] Implement style config creation with defaults in src/services/style_config.go
- [x] T094 [US5] Implement config extension (extends: parent) in src/services/style_config.go
- [x] T095 [US5] Implement style config export (YAML output) in src/services/style_config.go
- [x] T096 [US5] Implement style config import with validation in src/services/style_config.go
- [x] T097 [US5] Implement SDK LoadStyleConfig method in pkg/agents/client.go
- [x] T098 [US5] Implement SDK SaveStyleConfig method in pkg/agents/client.go
- [x] T099 [US5] Implement CLI style init command in src/cli/style.go
- [x] T100 [US5] Implement CLI style show command in src/cli/style.go
- [x] T101 [US5] Implement CLI style export command in src/cli/style.go
- [x] T102 [US5] Implement CLI style import command in src/cli/style.go
- [x] T103 [US5] Add observability spans and logging to style config operations in src/services/style_config.go

**Checkpoint**: User Story 5 complete - style configuration management operational

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [x] T104 [P] Create AI agent tool definitions in tools/agent/agent-tools.json
- [x] T105 [P] Add error types and codes matching CLI exit codes in pkg/agents/errors.go
- [x] T106 Validate all CLI commands against contracts/cli-interface.md
- [x] T107 Validate SDK against contracts/sdk-interface.md
- [x] T108 Run quickstart.md scenarios end-to-end
- [x] T109 Performance validation: style validation <5s for 500 sections
- [x] T110 Performance validation: consistency check <30s for 100 artifacts
- [x] T111 Build and verify cross-platform binaries

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Story 1 (Phase 3)**: Depends on Foundational - MVP milestone
- **User Story 2 (Phase 4)**: Depends on Foundational + parser from Phase 2
- **User Story 3 (Phase 5)**: Depends on Foundational + research library integration
- **User Story 4 (Phase 6)**: Depends on Foundational + parser from Phase 2
- **User Story 5 (Phase 7)**: Depends on Foundational + storage from Phase 2
- **Polish (Phase 8)**: Depends on all user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational - No dependencies on other stories
- **User Story 2 (P1)**: Can start after Foundational - Uses parser, no story dependencies
- **User Story 3 (P2)**: Can start after Foundational - Uses research library links
- **User Story 4 (P2)**: Can start after Foundational - Uses parser and research library
- **User Story 5 (P3)**: Can start after Foundational - Enhances US1 but independently testable

### Within Each User Story

- Models/interfaces before services
- Services before SDK wrappers
- SDK wrappers before CLI commands
- Core implementation before observability additions

### Parallel Opportunities

- T002-T009 (Setup phase - all package directories)
- T010-T021 (All model definitions)
- T032-T040 (All style rule implementations)
- T053-T058 (LLM provider implementations)
- T104-T105 (Polish phase tooling)

---

## Parallel Example: Phase 2 Foundation

```bash
# Launch all model definitions together:
Task: "Define Severity and RuleCategory enum types in src/models/enums.go"
Task: "Define StyleRule struct in src/models/style_rule.go"
Task: "Define StyleConfiguration struct in src/models/style_config.go"
Task: "Define StyleViolation struct in src/models/style_violation.go"
Task: "Define ConsistencyReport struct in src/models/consistency_report.go"
Task: "Define DriftRecord struct in src/models/drift_record.go"
Task: "Define CoverageReport struct in src/models/coverage_report.go"
```

---

## Parallel Example: User Story 1

```bash
# Launch all style rules in parallel:
Task: "Implement heading-hierarchy rule in src/style/rules/heading_hierarchy.go"
Task: "Implement broken-links rule in src/style/rules/broken_links.go"
Task: "Implement list-formatting rule in src/style/rules/list_formatting.go"
Task: "Implement code-block-language rule in src/style/rules/code_block_language.go"
Task: "Implement max-line-length rule in src/style/rules/max_line_length.go"
Task: "Implement terminology-consistency rule in src/style/rules/terminology.go"
Task: "Implement passive-voice rule in src/style/rules/passive_voice.go"
Task: "Implement sentence-length rule in src/style/rules/sentence_length.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL - blocks all stories)
3. Complete Phase 3: User Story 1 (Style Validation)
4. **STOP and VALIDATE**: Can validate documents and auto-fix violations
5. Demo/release MVP

### Incremental Delivery

1. Setup + Foundational → Foundation ready
2. Add User Story 1 → Style validation works → **MVP Release**
3. Add User Story 2 → Consistency checking works → Research integration release
4. Add User Story 3 → Drift detection works → Proactive monitoring release
5. Add User Story 4 → Coverage reporting works → Quality visibility release
6. Add User Story 5 → Style configuration works → Team customization release
7. Polish → Production ready

### Parallel Team Strategy

With multiple developers after Foundational phase:
- Developer A: User Story 1 (Style) + User Story 5 (Config)
- Developer B: User Story 2 (Consistency) - requires LLM expertise
- Developer C: User Story 3 (Drift) + User Story 4 (Coverage)

---

## Notes

- [P] tasks = different files, no dependencies on incomplete tasks
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Tests not included - add TDD tasks if desired
- AI agent tools (T104) can be parallelized with CLI work
- LLM integration (US2) is the most complex - consider starting early if team capacity allows
