# Quickstart: Document Monitoring Agents

**Feature**: 002-document-agents
**Date**: 2026-01-11

This guide helps you get started with DocForge Document Monitoring Agents in under 5 minutes.

## Prerequisites

- DocForge Research Library installed and initialized (001-research-library)
- LLM API key for consistency checking (Anthropic recommended)

## Installation

Document monitoring agents are included in the `dfr` binary (same as research library).

```bash
# Verify installation
dfr --version

# Set up LLM provider for consistency checking
export DOCFORGE_LLM_PROVIDER=anthropic
export DOCFORGE_LLM_API_KEY=your-api-key-here
```

## Quick Tour (CLI)

### 1. Validate Document Style

```bash
# Validate a markdown document
dfr validate docs/design.md

# Output:
# Validating: docs/design.md
#
# docs/design.md:15:1 error [heading-hierarchy] Heading skips from H1 to H3
# docs/design.md:42:1 warning [max-line-length] Line exceeds 120 characters
#
# Summary: 1 error, 1 warning in docs/design.md
```

### 2. Auto-Fix Style Violations

```bash
# Fix auto-correctable violations
dfr validate docs/design.md --fix

# Output:
# Fixed 1 violation:
#   Line 42: max-line-length (line wrapped)
#
# Remaining: 1 error (requires manual fix)
```

### 3. Check Research Consistency

```bash
# Check if document content matches linked research
dfr consistency docs/design.md

# Output:
# Checking consistency: docs/design.md
#
# ## Architecture (score: 0.95) ✓ consistent
# ## Performance (score: 0.65) ⚠ warning
#   Issue: Document claims 100ms response, research shows 150ms
#
# Overall score: 0.80
```

### 4. View Drift Status

```bash
# Check for research updates affecting documents
dfr drift

# Output:
# Drift Status
#
# docs/design.md
#   ## Performance
#     Artifact: art-abc12345 (v1 → v2)
#     Detected: 2 hours ago
#     Status: ⚠ unacknowledged
```

### 5. Acknowledge Drift

```bash
# Mark drift as reviewed
dfr drift --acknowledge lnk-a1b2c3d4

# Or acknowledge all drift for a document
dfr drift --acknowledge-all --document docs/design.md
```

### 6. Generate Coverage Report

```bash
# See which sections have research backing
dfr coverage docs/design.md

# Output:
# Coverage Report: docs/design.md
#
# Coverage: 75% (6/8 sections)
#
# Uncovered Sections:
#   ○ ## Deployment
#   ○ ## Monitoring
```

### 7. Customize Style Rules

```bash
# Initialize a custom style config
dfr style init --name team-standard

# View current rules
dfr style show
```

## Quick Tour (SDK)

### 1. Initialize Client

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    "github.com/docforge/agents"
    "github.com/docforge/research"
)

func main() {
    // Initialize research client first
    researchClient, err := research.NewClient(research.ClientOptions{
        StoragePath: ".docforge",
    })
    if err != nil {
        log.Fatal(err)
    }

    // Initialize agents client
    client, err := agents.NewClient(agents.ClientOptions{
        StoragePath:    ".docforge",
        ResearchClient: researchClient,
        LLMProvider: agents.LLMProviderConfig{
            Provider: "anthropic",
            APIKey:   os.Getenv("DOCFORGE_LLM_API_KEY"),
        },
    })
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()
    // Continue with operations...
}
```

### 2. Validate Document Style

```go
result, err := client.ValidateDocument(ctx, agents.ValidateRequest{
    DocumentPath: "docs/design.md",
    MinSeverity:  agents.SeverityWarning,
})
if err != nil {
    log.Fatal(err)
}

for _, v := range result.Violations {
    fmt.Printf("%s:%d [%s] %s\n",
        v.DocumentPath, v.Line, v.RuleID, v.Message)
}
```

### 3. Check Consistency

```go
report, err := client.CheckConsistency(ctx, agents.ConsistencyRequest{
    DocumentPath: "docs/design.md",
    Threshold:    0.7,
})
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Overall score: %.0f%%\n", report.OverallScore*100)
for _, s := range report.Sections {
    if len(s.Issues) > 0 {
        fmt.Printf("%s: %d issues\n", s.SectionRef, len(s.Issues))
    }
}
```

### 4. Get Coverage Report

```go
coverage, err := client.GetCoverageReport(ctx, agents.CoverageRequest{
    DocumentPath: "docs/design.md",
    Threshold:    80.0,
})
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Coverage: %.0f%%\n", coverage.CoveragePercentage)
if !coverage.ThresholdMet {
    fmt.Println("Uncovered:", coverage.UncoveredSections)
}
```

## Quick Tour (AI Agent)

### Tool: Validate Style

```json
{
  "tool": "document_validate_style",
  "parameters": {
    "document_path": "docs/design.md",
    "min_severity": "warning"
  }
}
```

### Tool: Check Consistency

```json
{
  "tool": "document_check_consistency",
  "parameters": {
    "document_path": "docs/design.md",
    "threshold": 0.7,
    "include_uncovered": true
  }
}
```

### Tool: Get Coverage

```json
{
  "tool": "document_get_coverage",
  "parameters": {
    "document_path": "docs/design.md",
    "threshold": 80
  }
}
```

## Common Workflows

### Pre-Publish Checklist

Run all checks before publishing a document:

```bash
# 1. Fix style issues
dfr validate docs/release-notes.md --fix

# 2. Check for remaining violations
dfr validate docs/release-notes.md
# (fix manually if any errors remain)

# 3. Verify research consistency
dfr consistency docs/release-notes.md

# 4. Check coverage meets threshold
dfr coverage docs/release-notes.md --threshold 80
```

### Weekly Documentation Review

```bash
# Check all docs for drift
dfr drift --unacknowledged

# Review and acknowledge each
dfr drift --acknowledge-all --document docs/design.md

# Generate coverage report for tracking
dfr coverage docs/ --format json -o coverage-report.json
```

### Setting Up Team Standards

```bash
# 1. Create team style config
dfr style init --name team-standard --interactive

# 2. Customize rules
# Edit .docforge/style/configs/style-team-standard.yaml

# 3. Validate with team config
dfr validate docs/ --config .docforge/style/configs/style-team-standard.yaml

# 4. Export for sharing
dfr style export --config team-standard > team-style.yaml
```

## Configuration

### Style Configuration

Create `.docforge/style/configs/custom.yaml`:

```yaml
version: "1.0"
name: custom
extends: default
rules:
  - id: max-line-length
    options:
      limit: 100
  - id: passive-voice
    enabled: false
```

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DOCFORGE_LLM_PROVIDER` | LLM provider (anthropic, openai) | anthropic |
| `DOCFORGE_LLM_API_KEY` | API key for LLM | (required) |
| `DOCFORGE_LLM_MODEL` | Specific model to use | provider default |
| `DOCFORGE_STYLE_CONFIG` | Default style config | default |

## Next Steps

- **CLI Reference**: See [contracts/cli-interface.md](contracts/cli-interface.md)
- **SDK Documentation**: See [contracts/sdk-interface.md](contracts/sdk-interface.md)
- **AI Agent Tools**: See [contracts/agent-tools.json](contracts/agent-tools.json)
- **Data Model**: See [data-model.md](data-model.md)
