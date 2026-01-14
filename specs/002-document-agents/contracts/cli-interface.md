# CLI Interface Contract: Document Monitoring Agents

**Feature**: 002-document-agents
**Date**: 2026-01-11
**Binary**: `dfr` (extends existing research library CLI)

## Command Overview

| Command | Description | User Story |
|---------|-------------|------------|
| `dfr validate` | Validate document against style rules | US1 |
| `dfr consistency` | Check research consistency | US2 |
| `dfr drift` | Show drift detection status | US3 |
| `dfr coverage` | Generate coverage report | US4 |
| `dfr style` | Manage style configurations | US5 |

## Style Validation Commands

### dfr validate

Validate a document against style rules.

```
dfr validate <document> [flags]

Arguments:
  document    Path to the markdown document to validate

Flags:
  --config <path>     Path to style configuration (default: .docforge/style/default.yaml)
  --fix               Auto-fix violations where possible
  --severity <level>  Minimum severity to report: error, warning, info (default: warning)
  --rule <id>         Check only specific rule(s), can be repeated
  --format <type>     Output format: text, json (default: text)
  -q, --quiet         Only output violations, no summary
  -o, --output <file> Write results to file instead of stdout

Exit Codes:
  0  No violations found (or all auto-fixed with --fix)
  1  Violations found
  2  Document or config not found
  3  Parse error
```

**Example Output (text)**:
```
Validating: docs/design.md

docs/design.md:15:1 error [heading-hierarchy] Heading skips from H1 to H3
  Found: ### Implementation
  Expected: ## (H2) before H3

docs/design.md:42:1 warning [max-line-length] Line exceeds 120 characters (145)
  Suggestion: Break line after "configuration"

docs/design.md:67:1 warning [code-block-language] Code block missing language
  Suggestion: Add language identifier (e.g., ```go)

Summary: 1 error, 2 warnings in docs/design.md
```

**Example Output (json)**:
```json
{
  "document": "docs/design.md",
  "violations": [
    {
      "id": "viol-12345678",
      "line": 15,
      "column": 1,
      "section": "## Overview",
      "ruleId": "heading-hierarchy",
      "severity": "error",
      "message": "Heading skips from H1 to H3",
      "suggestion": "Use ## (H2) before H3",
      "autoFixable": false
    }
  ],
  "summary": {
    "errors": 1,
    "warnings": 2,
    "info": 0
  }
}
```

## Research Consistency Commands

### dfr consistency

Check document sections against linked research.

```
dfr consistency <document> [flags]

Arguments:
  document    Path to the markdown document to check

Flags:
  --section <ref>     Check only specific section(s), can be repeated
  --threshold <float> Minimum consistency score (0.0-1.0, default: 0.7)
  --include-uncovered Include sections with no linked research
  --format <type>     Output format: text, json (default: text)
  -o, --output <file> Write results to file instead of stdout
  --provider <name>   LLM provider to use (default: from config)
  --model <name>      Specific model to use (default: provider default)

Exit Codes:
  0  All sections consistent (above threshold)
  1  Consistency issues found
  2  Document not found
  3  No linked research found
  4  LLM provider error
```

**Example Output (text)**:
```
Checking consistency: docs/design.md

## Architecture (score: 0.95) ✓ consistent
  Linked: art-550e8400, art-7b3c9d12

## Performance (score: 0.65) ⚠ warning
  Linked: art-abc12345

  Issue: outdated
    Document: "Response time is under 100ms"
    Research: "Latest benchmarks show 150ms average"
    Explanation: Document claims faster performance than research supports

## Security (score: N/A) ○ uncovered
  No linked research artifacts

Summary: 1 consistent, 1 warning, 1 uncovered
Overall score: 0.80
```

## Drift Detection Commands

### dfr drift

Show drift detection status.

```
dfr drift [flags]

Flags:
  --document <path>   Filter by specific document
  --artifact <id>     Filter by specific artifact
  --unacknowledged    Show only unacknowledged drift
  --acknowledge <id>  Acknowledge a drift record
  --acknowledge-all   Acknowledge all drift for a document (requires --document)
  --format <type>     Output format: text, json (default: text)
  --age <duration>    Filter by age (e.g., "24h", "7d")

Exit Codes:
  0  No unacknowledged drift
  1  Unacknowledged drift exists
  2  Specified document/artifact not found
```

**Example Output (text)**:
```
Drift Status

docs/design.md
  ## Architecture
    Artifact: art-550e8400 (v2 → v3)
    Detected: 2 hours ago
    Status: ⚠ unacknowledged

  ## Performance
    Artifact: art-abc12345 (v1 → v2)
    Detected: 1 day ago
    Status: ✓ acknowledged (by user@example.com)

docs/api-spec.md
  ## Authentication
    Artifact: art-def67890 (v1 → v2)
    Detected: 30 minutes ago
    Status: ⚠ unacknowledged

Summary: 2 unacknowledged, 1 acknowledged
```

### dfr drift --acknowledge

```
$ dfr drift --acknowledge lnk-a1b2c3d4
Acknowledged drift for link lnk-a1b2c3d4
  Document: docs/design.md ## Architecture
  Artifact: art-550e8400 (v3)
```

## Coverage Reporting Commands

### dfr coverage

Generate research coverage report.

```
dfr coverage <document> [flags]

Arguments:
  document    Path to the markdown document

Flags:
  --threshold <float> Coverage threshold percentage (0-100, default: none)
  --depth <int>       Maximum heading depth to analyze (1-6, default: 3)
  --format <type>     Output format: text, json, html (default: text)
  -o, --output <file> Write results to file instead of stdout
  --show-artifacts    Include linked artifact details

Exit Codes:
  0  Coverage meets threshold (or no threshold set)
  1  Coverage below threshold
  2  Document not found
```

**Example Output (text)**:
```
Coverage Report: docs/design.md

Coverage: 75% (6/8 sections)

Covered Sections:
  ✓ ## Overview (2 artifacts)
  ✓ ## Architecture (3 artifacts)
    ✓ ### Components (inherited)
    ✓ ### Data Flow (1 artifact)
  ✓ ## Performance (1 artifact)
  ✓ ## Security (2 artifacts)

Uncovered Sections:
  ○ ## Deployment
  ○ ## Monitoring

Threshold: 80% - NOT MET
```

## Style Configuration Commands

### dfr style init

Initialize a style configuration.

```
dfr style init [flags]

Flags:
  --name <name>       Configuration name (default: "custom")
  --extend <config>   Extend from existing config (default: "default")
  --path <dir>        Output directory (default: .docforge/style/configs/)
  --interactive       Interactive rule selection

Exit Codes:
  0  Configuration created
  1  Configuration already exists
  2  Parent config not found
```

### dfr style show

Show current style rules.

```
dfr style show [flags]

Flags:
  --config <path>     Path to style configuration (default: .docforge/style/default.yaml)
  --rule <id>         Show specific rule details
  --format <type>     Output format: text, json, yaml (default: text)

Exit Codes:
  0  Success
  2  Configuration not found
```

**Example Output**:
```
Style Configuration: default (v1.0)

Rules (8 total):

Structural:
  heading-hierarchy     error    Headings must not skip levels

Formatting:
  list-formatting       warning  Consistent list markers
  code-block-language   warning  Code blocks must specify language
  max-line-length       warning  Lines under 120 characters [autofix]

Links:
  broken-links          error    All links must resolve

Language:
  terminology-consistency warning  Consistent term usage
  passive-voice         info     Flag excessive passive voice
  sentence-length       info     Flag overly long sentences
```

### dfr style export / import

```
dfr style export --config <path> > my-style.yaml
dfr style import my-style.yaml --name "team-standard"
```

## Global Flags

All commands support these global flags (inherited from research library):

```
Global Flags:
  --data-dir <path>   DocForge data directory (default: .docforge)
  --verbose           Enable verbose output
  --debug             Enable debug logging
  --no-color          Disable colored output
  --help              Show help for command
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DOCFORGE_DATA_DIR` | Data directory path | `.docforge` |
| `DOCFORGE_LLM_PROVIDER` | LLM provider name | `anthropic` |
| `DOCFORGE_LLM_API_KEY` | LLM API key | (required for consistency) |
| `DOCFORGE_LLM_MODEL` | Default model | provider-specific |
| `DOCFORGE_STYLE_CONFIG` | Default style config | `default` |
