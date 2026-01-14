# Quickstart: Research Library

**Feature**: 001-research-library
**Date**: 2026-01-08

This guide helps you get started with the DocForge Research Library in under 5 minutes.

## Installation

### From Binary (Recommended)

```bash
# macOS (Apple Silicon)
curl -L https://github.com/docforge/research/releases/latest/download/dfr-darwin-arm64 -o dfr
chmod +x dfr
sudo mv dfr /usr/local/bin/

# macOS (Intel)
curl -L https://github.com/docforge/research/releases/latest/download/dfr-darwin-amd64 -o dfr

# Linux
curl -L https://github.com/docforge/research/releases/latest/download/dfr-linux-amd64 -o dfr

# Windows (PowerShell)
Invoke-WebRequest -Uri https://github.com/docforge/research/releases/latest/download/dfr-windows-amd64.exe -OutFile dfr.exe
```

### From Source

```bash
go install github.com/docforge/research/cmd/dfr@latest
```

### As Go Library

```bash
go get github.com/docforge/research
```

## Quick Tour (CLI)

### 1. Initialize a Research Corpus

The library auto-initializes when you create your first artifact. Storage is created in `.docforge/` in your current directory.

### 2. Create Your First Artifact

```bash
# From a web source (auto-fetch content)
dfr create --title "Go Best Practices" \
  --source https://go.dev/doc/effective_go \
  --fetch \
  --confidence high \
  --tags go,best-practices

# Output:
# Created artifact: art-550e8400
# Title: Go Best Practices
# Status: complete
```

### 3. Search Your Research

```bash
dfr search "error handling"

# Output:
# Found 2 results for "error handling"
#
# 1. [art-550e8400] Go Best Practices (score: 0.89)
#    Tags: go, best-practices
#    Confidence: high | Retrieved: 2026-01-08
```

### 4. View an Artifact

```bash
dfr get art-550e8400
```

### 5. Link to a Document

```bash
dfr link art-550e8400 --doc my-design-doc --section "## Error Handling" --type supports
```

### 6. Export Your Research

```bash
dfr export > research-backup.json
```

## Quick Tour (SDK)

### 1. Initialize Client

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/docforge/research"
)

func main() {
    client, err := research.NewClient(research.ClientOptions{
        StoragePath: ".docforge",
    })
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()

    // Continue with operations...
}
```

### 2. Create an Artifact

```go
artifact, err := client.CreateArtifact(ctx, research.CreateArtifactRequest{
    Title: "Go Best Practices",
    SourceRef: research.SourceReference{
        URL:        "https://go.dev/doc/effective_go",
        SourceType: research.SourceTypeWeb,
    },
    FetchURL:   true,
    Confidence: research.ConfidenceHigh,
    Tags:       []string{"go", "best-practices"},
})
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Created: %s\n", artifact.ID)
```

### 3. Search Artifacts

```go
results, err := client.Search(ctx, research.SearchRequest{
    Query: "error handling",
    Filters: &research.SearchFilters{
        Confidence: []research.ConfidenceLevel{research.ConfidenceHigh},
    },
    Limit: 10,
})
if err != nil {
    log.Fatal(err)
}

for _, r := range results.Results {
    fmt.Printf("[%s] %s (score: %.2f)\n",
        r.Artifact.ID, r.Artifact.Title, r.Score)
}
```

### 4. Link to Document

```go
link, err := client.LinkToDocument(ctx, research.LinkRequest{
    ArtifactID: artifact.ID,
    DocumentID: "my-design-doc",
    SectionRef: "## Error Handling",
    LinkType:   research.LinkTypeSupports,
})
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Created link: %s\n", link.ID)
```

## Quick Tour (AI Agent)

### Tool: Create Artifact

```json
{
  "tool": "research_create_artifact",
  "parameters": {
    "title": "Go Best Practices",
    "source_url": "https://go.dev/doc/effective_go",
    "source_type": "web",
    "fetch_url": true,
    "confidence": "high",
    "tags": ["go", "best-practices"]
  }
}
```

### Tool: Search

```json
{
  "tool": "research_search",
  "parameters": {
    "query": "error handling",
    "confidence": ["high"],
    "limit": 10
  }
}
```

### Tool: Link to Document

```json
{
  "tool": "research_link_to_document",
  "parameters": {
    "artifact_id": "art-550e8400",
    "document_id": "my-design-doc",
    "section_ref": "## Error Handling",
    "link_type": "supports"
  }
}
```

## Common Workflows

### Research-First Document Writing

1. **Gather research**: Create artifacts for all source material
2. **Organize**: Tag artifacts by topic/section
3. **Search**: Find relevant artifacts when writing each section
4. **Link**: Connect artifacts to document sections
5. **Track drift**: Monitor for research updates

```bash
# 1. Capture research
dfr create --title "Market Size Data" --source report.pdf --source-type document --confidence high --tags market,data

# 2. Find relevant research
dfr search "market size" --tags data

# 3. Link to document
dfr link art-xxx --doc quarterly-report --section "## Market Analysis"

# 4. Check what supports a section
dfr links --doc quarterly-report
```

### Re-Research and Version Tracking

```bash
# Update research with new information
dfr update art-550e8400 --content "Updated content..." --summary "Added Q4 2025 data"

# View version history
dfr history art-550e8400

# Compare versions
dfr diff art-550e8400 1 2
```

### Team Collaboration

```bash
# Export corpus for sharing
dfr export > team-research.json

# Import colleague's research
dfr import --conflict rename < colleague-research.json
```

## Next Steps

- **Full CLI Reference**: See [contracts/cli-interface.md](contracts/cli-interface.md)
- **SDK Documentation**: See [contracts/sdk-interface.md](contracts/sdk-interface.md)
- **AI Agent Tools**: See [contracts/agent-tools.json](contracts/agent-tools.json)
- **Data Model**: See [data-model.md](data-model.md)
