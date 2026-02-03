# Quickstart: PR/FAQ Workflow

**Feature**: 004-prfaq-workflow
**Date**: 2026-01-14
**Phase**: 1 (Design)

## Overview

Generate Amazon-style PR/FAQ documents from a simple writing prompt. The workflow automatically researches your topic, scores artifact quality, builds the document, and generates a citations page.

---

## CLI Usage

### Start a Workflow

```bash
# Start PR/FAQ generation from a writing prompt
docforge-research prfaq start "We're building an AI-powered code review tool that
automatically identifies bugs, security vulnerabilities, and style issues. It
integrates with GitHub and GitLab, runs on every pull request, and provides
inline suggestions with explanations."

# Output:
# Started workflow session: wfs-a1b2c3d4
# Stage: prompt_analysis (10%)
# Analyzing prompt and identifying research topics...
```

### Check Progress

```bash
# Get workflow status
docforge-research prfaq status wfs-a1b2c3d4

# Output:
# Session: wfs-a1b2c3d4
# Stage: research_gather (45%)
# Progress: Gathering research for 5 topics
# Topics:
#   - AI code review market size (2 artifacts)
#   - GitHub/GitLab integration patterns (1 artifact)
#   - Security vulnerability detection accuracy (gathering...)
#   - Developer productivity metrics (pending)
#   - Competitive analysis (pending)
```

### View Generated Document

```bash
# Get the completed PR/FAQ document
docforge-research prfaq get wfs-a1b2c3d4

# Output as markdown to stdout

# Save to file
docforge-research prfaq get wfs-a1b2c3d4 > prfaq-code-review.md
```

### JSON Output

```bash
# All commands support JSON output
docforge-research prfaq status wfs-a1b2c3d4 --json

# Output:
{
  "sessionId": "wfs-a1b2c3d4",
  "stage": "research_gather",
  "progress": 0.45,
  "stageDetail": "Gathering research for 5 topics",
  "isComplete": false
}
```

### Regenerate Sections

```bash
# Regenerate a specific section without restarting
docforge-research prfaq regenerate wfs-a1b2c3d4 --section solution

# Output:
# Regenerating section: solution
# Using 4 research artifacts
# Section regenerated successfully
```

### List Sessions

```bash
# List all workflow sessions
docforge-research prfaq list

# Filter by status
docforge-research prfaq list --completed
docforge-research prfaq list --stage research_gather
```

### View Research Artifacts

```bash
# List all artifacts for a session
docforge-research prfaq artifacts wfs-a1b2c3d4

# Output:
# Session: wfs-a1b2c3d4
# Artifacts: 5
#
# [1] art-12345678 - AI Code Review Market Analysis (Score: 0.85)
# [2] art-23456789 - GitHub Integration Patterns (Score: 0.72)
# [3] art-34567890 - Security Vulnerability Detection (Score: 0.78)
# ...

# View full artifact content
docforge-research prfaq artifacts wfs-a1b2c3d4 --id art-12345678
```

### Check Document Drift

```bash
# Check if cited research has been updated since document generation
docforge-research prfaq check wfs-a1b2c3d4

# Output:
# Session: wfs-a1b2c3d4
# Document: prfaq-87654321
# Status: UP TO DATE
# All 5 cited artifacts unchanged since document generation.

# Or if drift detected:
# Status: DRIFT DETECTED
# 2 artifacts have been updated:
#   - art-12345678: Updated 2 days ago (was cited at v1, now v2)
#   - art-23456789: Updated 1 day ago (was cited at v1, now v3)
# Run 'prfaq regenerate' to update affected sections.
```

---

## SDK Usage (Go)

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/docforge/research/pkg/prfaq"
)

func main() {
    ctx := context.Background()

    // Create workflow client
    client, err := prfaq.NewClient(".docforge")
    if err != nil {
        log.Fatal(err)
    }

    // Start workflow with progress callback
    prompt := `We're building an AI-powered code review tool that automatically
    identifies bugs, security vulnerabilities, and style issues.`

    sessionID, err := client.Start(ctx, prompt, func(status *prfaq.Status) {
        fmt.Printf("Stage: %s (%d%%)\n", status.Stage, int(status.Progress*100))
    })
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Workflow started: %s\n", sessionID)

    // Wait for completion
    doc, err := client.WaitForDocument(ctx, sessionID)
    if err != nil {
        log.Fatal(err)
    }

    // Access document sections
    fmt.Println("# " + doc.Title)
    fmt.Println()
    fmt.Println("## Press Release")
    fmt.Println(doc.Sections["headline"].Content)
    fmt.Println(doc.Sections["summary"].Content)

    // Access FAQs
    fmt.Println("\n## Frequently Asked Questions")
    for _, faq := range doc.FAQEntries {
        fmt.Printf("**Q: %s**\n", faq.Question)
        fmt.Printf("A: %s\n\n", faq.Answer)
    }

    // Access citations
    fmt.Println("\n## Citations")
    for _, cite := range doc.Citations {
        fmt.Printf("[%d] %s (Score: %.2f)\n", cite.Order, cite.ArtifactTitle, *cite.QualityScore)
    }
}
```

---

## AI Agent Integration

The PR/FAQ workflow exposes tool definitions for AI agent integration:

### Tool: prfaq_start

```json
{
  "name": "prfaq_start",
  "description": "Start a PR/FAQ generation workflow from a writing prompt",
  "parameters": {
    "prompt": {
      "type": "string",
      "description": "Feature description (minimum 50 characters)",
      "required": true
    }
  },
  "returns": {
    "sessionId": "string"
  }
}
```

### Tool: prfaq_status

```json
{
  "name": "prfaq_status",
  "description": "Check the status of a PR/FAQ workflow",
  "parameters": {
    "sessionId": {
      "type": "string",
      "required": true
    }
  },
  "returns": {
    "stage": "string",
    "progress": "number",
    "isComplete": "boolean"
  }
}
```

### Tool: prfaq_get

```json
{
  "name": "prfaq_get",
  "description": "Get the generated PR/FAQ document",
  "parameters": {
    "sessionId": {
      "type": "string",
      "required": true
    },
    "format": {
      "type": "string",
      "enum": ["markdown", "json"],
      "default": "markdown"
    }
  }
}
```

### Tool: prfaq_artifacts

```json
{
  "name": "prfaq_artifacts",
  "description": "List research artifacts generated for a PR/FAQ workflow",
  "parameters": {
    "sessionId": {
      "type": "string",
      "required": true
    },
    "artifactId": {
      "type": "string",
      "description": "Optional: specific artifact ID to view full content"
    }
  },
  "returns": {
    "artifacts": "array of artifact summaries with IDs, titles, and quality scores"
  }
}
```

### Tool: prfaq_check

```json
{
  "name": "prfaq_check",
  "description": "Check if cited research has drifted since document generation",
  "parameters": {
    "sessionId": {
      "type": "string",
      "required": true
    }
  },
  "returns": {
    "status": "string (UP_TO_DATE or DRIFT_DETECTED)",
    "driftedArtifacts": "array of artifacts that have changed"
  }
}
```

---

## Example Output

### Generated PR/FAQ Document

```markdown
# CodeGuard: AI-Powered Code Review for Modern Development Teams

## Press Release

**FOR IMMEDIATE RELEASE**

### CodeGuard Launches AI-Powered Code Review That Catches Bugs Before They Ship

*Automated code analysis integrates seamlessly with GitHub and GitLab*

**SAN FRANCISCO, CA** - Today, CodeGuard announces the launch of its AI-powered
code review platform that automatically identifies bugs, security vulnerabilities,
and style issues in every pull request.

Development teams waste countless hours on manual code reviews, often missing
critical issues that lead to production incidents. CodeGuard solves this by
providing instant, comprehensive analysis with inline suggestions and clear
explanations.

"CodeGuard caught a SQL injection vulnerability that three human reviewers
missed," said Sarah Chen, Engineering Lead at TechCorp. "It's like having a
senior security engineer review every line of code."

To get started with CodeGuard, visit https://codeguard.dev and install our
GitHub or GitLab app.

---

## Frequently Asked Questions

### Customer FAQs

**Q: How accurate is the bug detection?**
A: CodeGuard achieves 94% precision on common bug patterns, validated against
industry benchmarks. [1][2]

**Q: Does it slow down my CI/CD pipeline?**
A: Average analysis time is under 30 seconds for repositories up to 100k lines.
We run analysis in parallel with your tests. [3]

**Q: What languages are supported?**
A: Python, JavaScript, TypeScript, Go, Java, and Rust, with more coming soon.

### Internal FAQs

**Q: What's the competitive landscape?**
A: Primary competitors include Snyk, SonarQube, and CodeClimate. Our
differentiation is deeper AI analysis and superior explanations. [4][5]

---

## Citations

[1] "AI Code Analysis Benchmarks 2026" - IEEE Software (Score: 0.85)
[2] "Static Analysis Accuracy Study" - ACM SIGSOFT (Score: 0.78)
[3] "CI/CD Performance Optimization" - GitHub Engineering Blog (Score: 0.72)
[4] "Code Review Tool Market Analysis" - Gartner (Score: 0.88)
[5] "Developer Productivity Tools Report" - Stack Overflow (Score: 0.81)
```

---

## Error Handling

### Prompt Too Short

```bash
docforge-research prfaq start "Add login"

# Error: prompt must be at least 50 characters (got 9)
# Provide more detail about your feature or product concept.
```

### Workflow Not Complete

```bash
docforge-research prfaq get wfs-a1b2c3d4

# Error: workflow not complete
# Current stage: research_gather (45%)
# Use 'prfaq status' to check progress.
```

### Research Failures

When research cannot be gathered, the workflow continues with available data:

```bash
# Warning: 2 research topics had no results
# These claims will be marked as [unverified] in the document:
#   - "Market growing at 25% annually" (no supporting research)
#   - "90% of developers prefer automated reviews" (no supporting research)
```
