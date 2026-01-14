# DocForge Research Library

A CLI tool and Go library for managing research artifacts with full provenance tracking, versioning, quality scoring, and document monitoring.

## Features

### Research Library
- **Research Artifact Management**: Create, update, and organize research from web sources, documents, interviews, and observations
- **Full-Text Search**: Find artifacts by keywords, tags, confidence levels, and date ranges using Bleve search
- **Version History**: Track changes with automatic snapshots and unified diffs
- **Lineage Tracking**: Link artifacts to document sections with drift detection
- **Export/Import**: Share research across projects with conflict resolution

### Quality Scoring
- **Quality Assessment**: Score artifacts from 0.0 (verified false) to 1.0 (apodictically certain)
- **Audit Trail**: Track score changes with reasons and assessor identity
- **Quality Filtering**: Search and filter artifacts by quality score range

### Document Monitoring
- **Style Validation**: Check documents against configurable style rules with auto-fix
- **Consistency Checking**: LLM-powered analysis of document-to-research alignment
- **Coverage Reports**: Track which document sections have research backing
- **Drift Detection**: Detect when research updates affect linked documents

### Multiple Interfaces
- Command-line interface (CLI)
- Go SDK for programmatic access
- AI agent tool definitions

## Installation

### Pre-built Binaries

Download from the [releases page](https://github.com/Moose-zone/docforge/releases) or use:

```bash
# Linux (amd64)
curl -L -o docforge-research https://github.com/Moose-zone/docforge/releases/latest/download/docforge-research-linux-amd64
chmod +x docforge-research
sudo mv docforge-research /usr/local/bin/

# macOS (Apple Silicon)
curl -L -o docforge-research https://github.com/Moose-zone/docforge/releases/latest/download/docforge-research-darwin-arm64
chmod +x docforge-research
sudo mv docforge-research /usr/local/bin/

# macOS (Intel)
curl -L -o docforge-research https://github.com/Moose-zone/docforge/releases/latest/download/docforge-research-darwin-amd64
chmod +x docforge-research
sudo mv docforge-research /usr/local/bin/
```

### From Source

Requires Go 1.22+:

```bash
git clone https://github.com/Moose-zone/docforge.git
cd docforge
make build
# Binary is in bin/docforge-research
```

### As Go Library

```bash
go get github.com/Moose-zone/docforge
```

## Quick Start

### Initialize and Create Your First Artifact

```bash
# Initialize a research library (auto-creates on first use)
docforge-research init

# Create an artifact from a web source
docforge-research create \
  --title "Go Best Practices" \
  --source-type web \
  --url "https://go.dev/doc/effective_go" \
  --confidence high \
  --tags "go,best-practices"

# Create from manual content
docforge-research create \
  --title "Interview Notes" \
  --source-type interview \
  --content "Key findings from user interview..."
```

### Search Your Research

```bash
# Full-text search
docforge-research search "error handling"

# Filter by confidence and tags
docforge-research search "api design" --confidence high --tags architecture

# List all artifacts with a tag
docforge-research search --tags important
```

### Track Versions

```bash
# Update an artifact
docforge-research update art-550e8400 \
  --content "Updated content..." \
  --reason "Added Q4 data"

# View version history
docforge-research history art-550e8400

# Compare versions
docforge-research diff art-550e8400 1 2
```

### Link to Documents

```bash
# Link artifact to a document section
docforge-research link art-550e8400 \
  --doc my-design-doc \
  --section "## Technical Approach" \
  --type supports

# View links for an artifact
docforge-research links --artifact art-550e8400

# View links for a document
docforge-research links --doc my-design-doc
```

### Quality Scores

Assess the truthfulness of research artifacts on a scale from 0.0 to 1.0:

```bash
# Assign a quality score with reason
docforge-research quality set art-550e8400 0.85 \
  --reason "Verified against primary source" \
  --assessor "reviewer@example.com"

# View current quality score
docforge-research quality show art-550e8400

# View score history
docforge-research quality history art-550e8400

# Search by quality score
docforge-research search "api design" --quality-min 0.7
docforge-research search --quality-max 0.4  # Find low-quality for review
```

**Quality Score Scale:**

| Score | Interpretation |
|-------|----------------|
| 0.9 - 1.0 | Apodictically certain (proven, undeniable) |
| 0.7 - 0.9 | High confidence (well-verified) |
| 0.5 - 0.7 | Moderate confidence (reasonable support) |
| 0.3 - 0.5 | Low confidence (limited support) |
| 0.1 - 0.3 | Very low confidence (questionable) |
| 0.0 - 0.1 | Verified to be false or misleading |

### Document Monitoring

#### Style Validation

```bash
# Validate document style
docforge-research validate docs/design.md

# Auto-fix correctable violations
docforge-research validate docs/design.md --fix

# Use custom style config
docforge-research validate docs/design.md --config team-standard
```

#### Consistency Checking

Check if document content aligns with linked research (requires LLM API key):

```bash
# Set up LLM provider
export ANTHROPIC_API_KEY=your-key-here

# Check consistency
docforge-research consistency docs/design.md

# Check specific sections
docforge-research consistency docs/design.md --sections "## Architecture,## Performance"
```

#### Coverage Reports

```bash
# Generate coverage report
docforge-research coverage docs/design.md

# Set minimum threshold
docforge-research coverage docs/design.md --threshold 80

# Show detailed breakdown
docforge-research coverage docs/design.md --details
```

#### Drift Detection

Detect when research artifacts are updated but linked documents haven't been reviewed:

```bash
# Check for drift
docforge-research drift

# Show only unacknowledged drift
docforge-research drift --unacknowledged

# Acknowledge drift after review
docforge-research drift --acknowledge lnk-a1b2c3d4
```

### Export and Import

```bash
# Export all artifacts
docforge-research export --output backup.json

# Export with version history and links
docforge-research export --include-versions --include-links --output full-backup.json

# Import with conflict handling
docforge-research import --file colleague-research.json --conflict rename
```

## CLI Reference

### Global Flags

| Flag | Short | Description |
|------|-------|-------------|
| `--dir` | `-d` | Base directory for .docforge storage (default: .) |
| `--output` | `-o` | Output format: text, json (default: text) |
| `--verbose` | `-v` | Enable verbose output |
| `--help` | `-h` | Show help |

### Commands

#### Research Library

| Command | Description |
|---------|-------------|
| `init` | Initialize the research library |
| `create` | Create a new research artifact |
| `get` | Retrieve an artifact by ID |
| `list` | List all artifacts |
| `update` | Update an artifact (creates version snapshot) |
| `delete` | Soft-delete an artifact |
| `retry-fetch` | Retry fetching content for pending artifacts |
| `search` | Search artifacts with filters |
| `history` | Show version history |
| `diff` | Compare two versions |
| `link` | Link artifact to document section |
| `unlink` | Remove a link |
| `links` | Show links for artifact or document |
| `export` | Export artifacts to JSON |
| `import` | Import artifacts from JSON |
| `info` | Show corpus statistics |
| `completion` | Generate shell completions |

#### Quality Scoring

| Command | Description |
|---------|-------------|
| `quality set` | Assign or update quality score for an artifact |
| `quality show` | Display current quality score |
| `quality history` | View quality score change history |

#### Document Monitoring

| Command | Description |
|---------|-------------|
| `validate` | Check document against style rules |
| `consistency` | Check document-to-research consistency |
| `coverage` | Generate research coverage report |
| `drift` | Detect and manage research drift |
| `style init` | Initialize custom style configuration |
| `style show` | Display current style rules |

### Shell Completions

```bash
# Bash
source <(docforge-research completion bash)

# Zsh
docforge-research completion zsh > "${fpath[1]}/_docforge-research"

# Fish
docforge-research completion fish > ~/.config/fish/completions/docforge-research.fish
```

## Go SDK

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/Moose-zone/docforge/pkg/research"
)

func main() {
    ctx := context.Background()

    // Create client
    client, err := research.NewClient(ctx, research.WithBaseDir("."))
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close(ctx)

    // Create artifact
    artifact, err := client.CreateArtifact(ctx, research.CreateRequest{
        Title:      "Go Best Practices",
        SourceType: "web",
        URL:        "https://go.dev/doc/effective_go",
        Confidence: "high",
        Tags:       []string{"go", "best-practices"},
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Created: %s\n", artifact.ID)

    // Search
    results, err := client.Search(ctx, research.SearchRequest{
        Query:      "error handling",
        Confidence: "high",
        Limit:      10,
    })
    if err != nil {
        log.Fatal(err)
    }
    for _, r := range results.Artifacts {
        fmt.Printf("[%s] %s (score: %.2f)\n", r.ID, r.Title, r.Score)
    }

    // Link to document
    link, err := client.LinkToDocument(ctx, artifact.ID, research.LinkRequest{
        DocumentID: "design-doc",
        Section:    "## Error Handling",
        LinkType:   "supports",
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Linked: %s\n", link.ID)

    // Set quality score
    scoreResult, err := client.SetQualityScore(ctx, research.SetQualityScoreInput{
        ArtifactID: artifact.ID,
        Score:      0.85,
        Reason:     "Verified against official documentation",
        Assessor:   "reviewer@example.com",
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Quality score set: %.2f\n", scoreResult.Score)

    // Get quality score
    score, err := client.GetQualityScore(ctx, artifact.ID)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Current score: %.2f by %s\n", score.Value, score.Assessor)
}
```

## AI Agent Tools

The library provides tool definitions for AI agent integration. See `tools/agent/` for full schemas.

### Research Tools (`research-tools.json`)
- `create_artifact` - Create a new research artifact
- `get_artifact` - Retrieve an artifact by ID
- `search_artifacts` - Search with filters
- `update_artifact` - Update an artifact
- `delete_artifact` - Soft-delete an artifact
- `get_version_history` - Get version history
- `diff_versions` - Compare versions
- `link_to_document` - Link artifact to document
- `get_artifact_links` - Get links for an artifact
- `get_document_links` - Get links for a document
- `get_corpus_info` - Get corpus statistics
- `export_artifacts` - Export to JSON
- `import_artifacts` - Import from JSON

### Quality Tools (`quality-tools.json`)
- `set_quality_score` - Assign or update quality score
- `get_quality_score` - Retrieve current quality score
- `get_quality_history` - Get score change history
- `search_by_quality` - Search artifacts by quality range
- `get_quality_summary` - Get library-wide quality statistics

### Document Agent Tools (`agent-tools.json`)
- `document_validate_style` - Validate document style
- `document_check_consistency` - Check research consistency
- `document_get_coverage` - Get coverage report
- `document_get_drift` - Check for research drift
- `document_acknowledge_drift` - Acknowledge reviewed drift

## Data Model

### Artifact

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | Unique ID (format: `art-<8 hex chars>`) |
| `title` | string | Artifact title |
| `content` | string | Full content |
| `contentStatus` | enum | `complete`, `pending`, `deleted` |
| `confidence` | enum | `high`, `medium`, `low` |
| `tags` | []string | Categorization tags |
| `sourceRef` | object | Source reference with URL/path |
| `version` | int | Current version number |
| `createdAt` | timestamp | Creation time |
| `updatedAt` | timestamp | Last update time |

### Source Types

- `web` - Web page or API
- `document` - Local file (PDF, Word, etc.)
- `interview` - Interview notes
- `observation` - Direct observation or manual entry

### Link Types

- `supports` - Artifact supports the document claim
- `contradicts` - Artifact contradicts the document claim
- `related` - General relationship

### Quality Score

| Field | Type | Description |
|-------|------|-------------|
| `value` | float64 | Score between 0.0 and 1.0 |
| `assessor` | string | Who assigned the score |
| `timestamp` | timestamp | When score was assigned |
| `reason` | string | Explanation for the score |

Quality scores are stored with full history - every change is recorded with the previous score, new score, reason, and assessor.

## Storage

The library uses file-system storage in `.docforge/`:

```
.docforge/
├── artifacts/
│   └── art-xxxxxxxx/
│       ├── artifact.json      # Current artifact state
│       ├── quality.json       # Quality score and history
│       └── versions/
│           ├── 1.json         # Version snapshots
│           ├── 2.json
│           └── ...
├── links/
│   └── links.json             # All document links
├── reports/
│   ├── coverage/              # Coverage reports
│   └── consistency/           # Consistency reports
├── style/
│   └── configs/               # Custom style configurations
└── index/                     # Bleve search index
```

This structure is git-friendly and can be committed to version control for team collaboration.

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | General error |
| 2 | Library not initialized |
| 3 | Artifact/resource not found |
| 4 | Validation error |
| 5 | Conflict error |
| 6 | I/O error |

## Development

### Build

```bash
make build          # Build binary
make test           # Run tests
make lint           # Run linter
make clean          # Clean build artifacts
```

### Cross-Platform Builds

```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o bin/docforge-research-linux-amd64 ./cmd/docforge-research

# macOS (Intel)
GOOS=darwin GOARCH=amd64 go build -o bin/docforge-research-darwin-amd64 ./cmd/docforge-research

# macOS (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o bin/docforge-research-darwin-arm64 ./cmd/docforge-research

# Windows
GOOS=windows GOARCH=amd64 go build -o bin/docforge-research-windows-amd64.exe ./cmd/docforge-research
```

## License

MIT License - see LICENSE file for details.
