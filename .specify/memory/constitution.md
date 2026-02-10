<!--
SYNC IMPACT REPORT
==================
Version Change: 0.0.0 → 1.0.0 (MAJOR - Initial ratification)

Modified Principles: N/A (Initial version)

Added Sections:
  - Core Principles (7 principles defined)
    - I. Research-First Foundation (document philosophy)
    - II. Audience and Language Awareness (document philosophy)
    - III. Multi-Stage Iteration (document philosophy)
    - IV. Cross-Document Consistency (document philosophy)
    - V. Drift Detection and Synchronization (document philosophy)
    - VI. Library-First Architecture (software architecture)
    - VII. Multi-Interface Accessibility (software architecture)
  - Development Constraints
  - Quality Gates
  - Governance

Removed Sections: None

Templates Requiring Updates:
  - .specify/templates/plan-template.md: ✅ Compatible (Constitution Check section exists)
  - .specify/templates/spec-template.md: ✅ Compatible (Requirements/testing sections align)
  - .specify/templates/tasks-template.md: ✅ Compatible (Phase structure supports iterative development)

Follow-up TODOs: None
-->

# DocForge Constitution

DocForge is a research-centric document creation platform that enables iterative development of
high-quality, Amazon-style narrative documents. It supports multiple document formats from shared
research, with built-in audience awareness, multi-language support, and automatic drift detection.

## Core Principles

### I. Research-First Foundation

All document creation MUST begin with structured research that exists independently of any document.

- Research artifacts MUST be stored separately from documents and be reusable
- Multiple documents MAY be generated from the same research corpus
- Research MUST capture sources, confidence levels, and temporal validity
- Re-research MUST be supported without destroying previous research versions
- Research lineage MUST be traceable from any document back to source materials
- Documents MUST NOT contain facts that are not grounded in research artifacts

**Rationale**: Separating research from documents enables reuse, maintains source traceability, and
allows research to evolve independently. This mirrors Amazon's practice of deep research before
writing narratives.

### II. Audience and Language Awareness

All document development MUST begin with explicit definition of target audiences and languages.

- Target audiences MUST be defined before document drafting begins
- Each audience definition MUST include: role, expertise level, key concerns, and success criteria
- Target languages MUST be declared upfront to inform terminology and structure choices
- Terminology MUST be calibrated to audience expertise (technical depth, jargon tolerance)
- Documents MAY have multiple audience variants generated from the same research
- Translation is not sufficient; documents MUST be adapted for cultural and professional context

**Rationale**: Amazon-style documents succeed because they are written for specific readers. Early
audience definition prevents the common failure of documents that satisfy no one by trying to
address everyone.

### III. Multi-Stage Iteration

Document development MUST follow defined stages with explicit quality gates between them.

- Stage progression: Research → Outline → Draft → Review → Refine → Publish
- Each stage MUST have defined entry and exit criteria
- Documents MUST NOT advance stages without meeting exit criteria
- Iteration within stages is encouraged; regression to earlier stages MUST be explicit
- Stage artifacts MUST be preserved for audit and learning purposes
- Users MUST be able to pause and resume at any stage

**Rationale**: Multi-stage development with gates prevents premature optimization and ensures each
aspect of document quality receives focused attention. This reflects the iterative refinement
process behind effective 6-pagers.

### IV. Cross-Document Consistency

Documents sharing research or domain MUST maintain terminological and factual consistency.

- Shared terminology MUST be defined in glossaries linked to research
- Facts appearing in multiple documents MUST reference the same research artifacts
- Inconsistencies between documents MUST be detected and flagged automatically
- Style guides MAY be defined per project or document family
- Cross-references between related documents MUST be maintained and validated

**Rationale**: Consistency builds credibility. Readers who encounter contradictions between related
documents lose trust in all of them. Automated consistency checking scales this discipline.

### V. Drift Detection and Synchronization

The system MUST detect when research changes and propagate updates to affected documents.

- Research changes MUST trigger drift analysis on dependent documents
- Drift reports MUST identify: affected sections, severity, and suggested updates
- Users MUST be notified of drift but retain control over update acceptance
- Automatic updates MUST be available for low-risk changes (e.g., statistics, dates)
- High-impact changes MUST require human review before document modification
- Drift history MUST be maintained for audit purposes

**Rationale**: Documents decay as underlying facts change. Proactive drift detection prevents
document staleness and maintains the research-document link over time.

### VI. Library-First Architecture

DocForge functionality MUST be implemented as composable, independently testable libraries.

- Each capability (research, drafting, consistency checking, drift detection) MUST be a separate library
- Libraries MUST be usable independently without the full DocForge stack
- Libraries MUST define explicit contracts for inputs and outputs
- Libraries MUST support both programmatic and CLI invocation
- Test coverage MUST be sufficient for confident independent releases
- Dependencies between libraries MUST be explicit and minimal

**Rationale**: Modular architecture enables incremental development, easier testing, and allows
users to adopt only the capabilities they need. It also enables the multi-interface goal.

### VII. Multi-Interface Accessibility

All DocForge capabilities MUST be accessible through CLI, AI agent integration, and programmatic SDK.

- CLI MUST follow Unix conventions: stdin/args input, stdout output, stderr errors
- CLI MUST support JSON and human-readable output formats
- SDK MUST expose all CLI capabilities with idiomatic language bindings
- AI agent integration MUST work through well-documented tool definitions
- All interfaces MUST provide equivalent functionality (no interface-specific features)
- Error messages MUST be actionable regardless of interface

**Rationale**: Different users and contexts require different interfaces. A researcher may prefer
CLI pipelines, an AI assistant needs tool definitions, and an application needs SDK integration.
Parity ensures no user is disadvantaged by their interface choice.

## Development Constraints

### Document Format Standards

- Amazon-style formats supported: 6-pager narratives, PR/FAQ, 1-pager briefs
- Documents MUST be representable in Markdown for portability
- Rich formats (PDF, DOCX) MUST be generated from Markdown source
- Document metadata MUST include: audience, language, research links, stage, version

### Research Standards

- Research artifacts MUST include provenance (source, date retrieved, confidence)
- Research MUST be versioned to support drift detection
- Research MAY include structured data, unstructured notes, and source documents

### Technology Standards

- All code MUST pass linting and formatting checks before commit
- Dependencies MUST be explicitly declared and version-pinned
- Security vulnerabilities in dependencies MUST be addressed promptly
- Credentials and secrets MUST NOT be committed to version control

## Quality Gates

### Code Review Requirements

- All changes MUST be reviewed by at least one other developer
- Reviews MUST verify compliance with this constitution
- Reviews MUST check for security vulnerabilities
- Reviews MUST verify adequate test coverage

### Document Quality Gates

- Research gate: Sources validated, confidence levels assigned
- Outline gate: Structure reviewed against audience needs
- Draft gate: Content complete, terminology consistent
- Review gate: Peer feedback incorporated
- Publish gate: Final approval, version tagged

## Governance

### Amendment Process

This constitution supersedes all other development practices and guidelines.

- Amendments MUST be proposed as pull requests to this document
- Amendments MUST include rationale for the change
- Amendments MUST specify migration plan for existing code/documents if applicable
- Amendments require approval from project maintainers
- Version MUST be updated according to semantic versioning rules:
  - MAJOR: Removal or redefinition of principles
  - MINOR: Addition of principles or material expansion
  - PATCH: Clarifications and wording improvements

### Compliance

- All pull requests MUST verify compliance with these principles
- Complexity that violates principles MUST be documented and justified
- Runtime development guidance is provided in project documentation

**Version**: 1.0.0 | **Ratified**: 2026-01-08 | **Last Amended**: 2026-01-08
