# DocForge Research Library

A CLI tool and Go library for managing research artifacts with full provenance tracking, versioning, and lineage detection.

## Features

- **Research Artifact Management**: Create, update, and organize research from web sources, documents, interviews, and observations
- **Full-Text Search**: Find artifacts by keywords, tags, confidence levels, and date ranges using Bleve search
- **Version History**: Track changes with automatic snapshots and unified diffs
- **Lineage Tracking**: Link artifacts to document sections with drift detection
- **Export/Import**: Share research across projects with conflict resolution
- **Multiple Interfaces**: CLI, Go SDK, and AI agent tools

## Installation

### Pre-built Binaries

Download from the [releases page](https://github.com/docforge/research/releases) or use:

```bash
# Linux (amd64)
curl -L -o docforge-research https://github.com/docforge/research/releases/latest/download/docforge-research-linux-amd64
chmod +x docforge-research
sudo mv docforge-research /usr/local/bin/

# macOS (Apple Silicon)
curl -L -o docforge-research https://github.com/docforge/research/releases/latest/download/docforge-research-darwin-arm64
chmod +x docforge-research
sudo mv docforge-research /usr/local/bin/

# macOS (Intel)
curl -L -o docforge-research https://github.com/docforge/research/releases/latest/download/docforge-research-darwin-amd64
chmod +x docforge-research
sudo mv docforge-research /usr/local/bin/
```

### From Source

Requires Go 1.22+:

```bash
git clone https://github.com/docforge/research.git
cd research
make build
# Binary is in bin/docforge-research
```

### As Go Library

```bash
go get github.com/docforge/research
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

    "github.com/docforge/research/pkg/research"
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
}
```

## AI Agent Tools

The library provides tool definitions for AI agent integration. See `tools/agent/research-tools.json` for the full schema.

Available tools:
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

## Storage

The library uses file-system storage in `.docforge/`:

```
.docforge/
├── artifacts/
│   └── art-xxxxxxxx/
│       ├── artifact.json      # Current artifact state
│       └── versions/
│           ├── 1.json         # Version snapshots
│           ├── 2.json
│           └── ...
├── links/
│   └── links.json             # All document links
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
