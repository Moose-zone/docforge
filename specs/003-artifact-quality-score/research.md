# Research: Artifact Quality Score

**Feature**: 003-artifact-quality-score
**Date**: 2026-01-13

## Technical Decisions

### 1. Storage Pattern for Quality Scores

**Decision**: Store quality scores in a separate JSON file per artifact, alongside the artifact data.

**Rationale**:
- Follows existing pattern used by artifact versions (`versions/` subdirectory)
- Allows quality score history to grow independently of artifact data
- Enables atomic updates to quality scores without touching artifact files
- Supports the indefinite retention requirement without bloating artifact files

**Alternatives Considered**:
- Embed in artifact JSON: Rejected because history would bloat the artifact file and violate separation of concerns
- Central quality scores file: Rejected because it would become a bottleneck for concurrent access and grow unboundedly
- Database storage: Rejected to maintain consistency with existing file-based architecture

**Storage Layout**:
```
.docforge/artifacts/{artifact-id}/
├── artifact.json          # Existing artifact data
├── versions/              # Existing version history
└── quality.json           # NEW: Current score + history
```

### 2. Quality Score Data Structure

**Decision**: Use a single file containing both current score and full history.

**Rationale**:
- Single file read for both current score and history queries
- Atomic updates ensure consistency between current score and history
- History is append-only, making concurrent access safe with last-write-wins semantics
- Matches clarified requirement: single authoritative score with full history

**Structure**:
```json
{
  "currentScore": {
    "value": 0.85,
    "assessor": "user@example.com",
    "timestamp": "2026-01-13T10:30:00Z"
  },
  "history": [
    {
      "previousScore": null,
      "newScore": 0.9,
      "reason": "Initial assessment",
      "assessor": "user@example.com",
      "timestamp": "2026-01-10T09:00:00Z"
    },
    {
      "previousScore": 0.9,
      "newScore": 0.85,
      "reason": "Corrected after peer review",
      "assessor": "other@example.com",
      "timestamp": "2026-01-13T10:30:00Z"
    }
  ]
}
```

### 3. Filtering by Quality Score

**Decision**: Extend existing Bleve search index to include quality score field.

**Rationale**:
- Bleve already used for artifact search (tags, content, etc.)
- Numeric range queries are natively supported
- Meets <3s performance target for 10k+ artifacts
- No new dependencies required

**Alternatives Considered**:
- In-memory filtering: Works for small libraries but won't scale to 10k+ artifacts
- Separate score index file: Additional complexity without clear benefit

**Implementation**:
- Add `qualityScore` field to Bleve document mapping
- Support `nil` value for unassessed artifacts (excluded from range queries by default)
- Update index on score changes

### 4. Integration with Existing Reports

**Decision**: Extend CoverageReport and ConsistencyReport models to include quality score metadata.

**Rationale**:
- Minimal changes to existing report generation
- Quality scores are optional additions, not breaking changes
- Follows existing pattern of adding metadata to report sections

**Implementation**:
- Add `QualityScore *float64` field to artifact references in reports
- Display "not assessed" when nil
- No changes to report generation logic, only output formatting

### 5. Assessor Identity

**Decision**: Use simple string identifier for assessor, matching existing system patterns.

**Rationale**:
- Existing system doesn't have formal user authentication
- Assessor field serves audit purposes, not access control
- Consistent with how other metadata (e.g., version updater) is tracked
- Can be enhanced later if authentication is added

**Alternatives Considered**:
- Formal user entity: Overengineering for current requirements
- Anonymous-only: Doesn't meet FR-010 requirement for assessor tracking

### 6. Concurrency Handling

**Decision**: Last-write-wins with timestamp ordering, all writes preserved in history.

**Rationale**:
- Matches clarified requirement from spec
- Simple to implement with file-based storage
- History provides complete audit trail even in concurrent scenarios
- Acceptable for research quality assessment use case (not financial transactions)

**Implementation**:
- Read current file, append to history, write atomically
- Use timestamp from request, not file write time
- If two concurrent writes occur, file system determines winner, both are in history

## Best Practices Applied

### Go Patterns

1. **Table-driven validation**: Use constant-based validation for score range (0.0-1.0)
2. **Functional options**: Extend existing ClientOption pattern for SDK
3. **Context propagation**: All operations accept context for cancellation/tracing
4. **Error wrapping**: Use `fmt.Errorf("context: %w", err)` pattern

### CLI Patterns

1. **Subcommand structure**: `dfr quality set`, `dfr quality show`, `dfr quality history`
2. **Consistent flags**: `--artifact`, `--score`, `--reason`, `--assessor`
3. **Output formats**: Support both text and JSON output (existing pattern)

### Testing Patterns

1. **Unit tests**: Validate score range, history ordering, storage operations
2. **Integration tests**: End-to-end CLI command testing
3. **Contract tests**: Verify CLI output matches documented interface

## Open Questions Resolved

| Question | Resolution | Source |
|----------|------------|--------|
| History retention | Indefinite (never delete) | Clarification session |
| Multiple assessors | Single authoritative score, any user can update | Clarification session |
| Concurrent updates | Last write wins by timestamp | Clarification session |
| Score precision | 4 decimal places | Spec FR-002 |
| Unassessed artifacts | Null/nil value, excluded from score filters | Spec FR-006 |
