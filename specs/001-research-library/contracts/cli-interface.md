# CLI Interface Contract: Research Library

**Feature**: 001-research-library
**Date**: 2026-01-08
**Binary**: `docforge-research` (or `dfr` alias)

## Global Flags

```
--config, -c    Path to config file (default: .docforge/config.json)
--storage, -s   Path to storage directory (default: .docforge)
--format, -f    Output format: json, text (default: text)
--quiet, -q     Suppress non-essential output
--verbose, -v   Enable verbose logging
--trace         Enable distributed tracing
```

## Commands

### Artifact Management

#### `create` - Create a new research artifact

```bash
dfr create [flags] [content]

Flags:
  --title, -t       Artifact title (required)
  --source, -s      Source URL or file path
  --source-type     Source type: web, document, interview, observation (default: web)
  --confidence      Confidence level: high, medium, low (default: medium)
  --tags            Comma-separated tags
  --fetch           Fetch content from source URL (default: false)
  --stdin           Read content from stdin

Examples:
  # Create from URL with auto-fetch
  dfr create --title "Go CLI Guide" --source https://example.com/guide --fetch

  # Create from file
  dfr create --title "Interview Notes" --source ./notes.txt --source-type document

  # Create from stdin
  echo "Research content..." | dfr create --title "Manual Entry" --source-type observation --stdin

  # Create with inline content
  dfr create --title "Quick Note" --source-type observation "This is the content"

Output (text):
  Created artifact: art-550e8400
  Title: Go CLI Guide
  Status: complete
  Confidence: medium

Output (json):
  {"id":"art-550e8400","title":"Go CLI Guide","contentStatus":"complete",...}
```

#### `get` - Retrieve an artifact

```bash
dfr get <artifact-id> [flags]

Flags:
  --version, -V     Get specific version (default: current)
  --content-only    Output only the content (useful for piping)

Examples:
  dfr get art-550e8400
  dfr get art-550e8400 --version 2
  dfr get art-550e8400 --content-only | less

Output (text):
  ID: art-550e8400
  Title: Go CLI Guide
  Version: 2
  Status: complete
  Confidence: high
  Tags: go, cli, best-practices
  Source: https://example.com/guide (web)
  Retrieved: 2026-01-08T10:30:00Z

  Content:
  ---
  [Full content here...]
```

#### `update` - Update an artifact

```bash
dfr update <artifact-id> [flags] [content]

Flags:
  --title           New title
  --content         New content (or use --stdin)
  --stdin           Read new content from stdin
  --confidence      New confidence level
  --tags            Replace tags (comma-separated)
  --add-tags        Add tags (comma-separated)
  --remove-tags     Remove tags (comma-separated)
  --summary, -m     Change summary for version history

Examples:
  dfr update art-550e8400 --title "Updated Title" --summary "Fixed typo"
  cat updated.txt | dfr update art-550e8400 --stdin --summary "Full content update"
  dfr update art-550e8400 --add-tags "important,verified"

Output (text):
  Updated artifact: art-550e8400
  New version: 3
  Changes: title, content
```

#### `delete` - Soft-delete an artifact

```bash
dfr delete <artifact-id> [flags]

Flags:
  --force, -f       Skip confirmation prompt

Examples:
  dfr delete art-550e8400
  dfr delete art-550e8400 --force

Output (text):
  Deleted artifact: art-550e8400
  Note: Artifact soft-deleted. Document links preserved.
```

#### `retry-fetch` - Retry fetching content for pending artifact

```bash
dfr retry-fetch <artifact-id>

Examples:
  dfr retry-fetch art-550e8400

Output (text):
  Fetched content for: art-550e8400
  Status: pending → complete
  Content length: 15432 bytes
```

### Search

#### `search` - Search artifacts

```bash
dfr search <query> [flags]

Flags:
  --confidence      Filter by confidence: high, medium, low (comma-separated)
  --source-type     Filter by source type (comma-separated)
  --tags            Filter by tags (comma-separated, AND logic)
  --from            Filter by date from (YYYY-MM-DD)
  --to              Filter by date to (YYYY-MM-DD)
  --status          Filter by status: complete, pending, deleted
  --limit, -n       Maximum results (default: 20)
  --offset          Skip first N results
  --sort            Sort by: relevance, date, title (default: relevance)
  --order           Sort order: asc, desc (default: desc)

Examples:
  dfr search "go best practices"
  dfr search "api design" --confidence high --tags architecture
  dfr search "kubernetes" --from 2026-01-01 --limit 50
  dfr search "" --tags important --sort date  # List by tag

Output (text):
  Found 3 results for "go best practices"

  1. [art-550e8400] Go CLI Best Practices (score: 0.95)
     Tags: go, cli, best-practices
     Confidence: high | Retrieved: 2026-01-08

  2. [art-7b3c9d12] Effective Go Patterns (score: 0.82)
     Tags: go, patterns
     Confidence: medium | Retrieved: 2026-01-05

  3. [art-abc12345] Go Error Handling (score: 0.71)
     Tags: go, errors
     Confidence: high | Retrieved: 2026-01-03

Output (json):
  {"total":3,"results":[{"artifact":{"id":"art-550e8400",...},"score":0.95},...]}
```

### Version History

#### `history` - Show version history

```bash
dfr history <artifact-id> [flags]

Flags:
  --limit, -n       Maximum versions to show (default: all)

Examples:
  dfr history art-550e8400

Output (text):
  Version history for: art-550e8400 (Go CLI Best Practices)

  v3 (current) - 2026-01-08T14:45:00Z
     Summary: Added security section

  v2 - 2026-01-08T12:00:00Z
     Summary: Fixed formatting

  v1 - 2026-01-08T10:30:00Z
     Summary: Initial capture
```

#### `diff` - Compare versions

```bash
dfr diff <artifact-id> <version1> <version2>

Examples:
  dfr diff art-550e8400 1 2
  dfr diff art-550e8400 2 3

Output (text):
  Diff: art-550e8400 v2 → v3

  @@ -45,3 +45,15 @@
   existing content...
  +## Security Considerations
  +
  +When building CLI tools, consider:
  +- Input validation
  +- Secure credential storage
  ...
```

### Lineage Tracking

#### `link` - Link artifact to document

```bash
dfr link <artifact-id> [flags]

Flags:
  --doc, -d         Document ID (required)
  --section         Section reference (required)
  --type            Link type: supports, contradicts, related (default: supports)

Examples:
  dfr link art-550e8400 --doc doc-123 --section "## Technical Approach" --type supports

Output (text):
  Created link: lnk-a1b2c3d4
  Artifact: art-550e8400 → Document: doc-123
  Section: ## Technical Approach
  Type: supports
```

#### `unlink` - Remove document link

```bash
dfr unlink <link-id>

Examples:
  dfr unlink lnk-a1b2c3d4
```

#### `links` - Show artifact or document links

```bash
dfr links [flags]

Flags:
  --artifact, -a    Show links for artifact ID
  --doc, -d         Show links for document ID

Examples:
  dfr links --artifact art-550e8400
  dfr links --doc doc-123

Output (text):
  Links for artifact: art-550e8400 (Go CLI Best Practices)

  1. [lnk-a1b2c3d4] → doc-123 / ## Technical Approach
     Type: supports | Created: 2026-01-08T15:00:00Z

  2. [lnk-e5f6g7h8] → doc-456 / ## Implementation
     Type: supports | Created: 2026-01-08T16:30:00Z
```

### Export/Import

#### `export` - Export artifacts

```bash
dfr export [flags] > archive.json

Flags:
  --ids             Specific artifact IDs (comma-separated, default: all)
  --include-links   Include document links (default: true)
  --include-history Include version history (default: true)

Examples:
  dfr export > full-backup.json
  dfr export --ids art-550e8400,art-7b3c9d12 > selected.json
  dfr export --include-history=false > current-only.json

Output (json to stdout):
  {"exportedAt":"2026-01-08T17:00:00Z","artifacts":[...],"links":[...]}

Output (text to stderr):
  Exported 42 artifacts (15 with history)
  Export complete: 42 artifacts, 28 links
```

#### `import` - Import artifacts

```bash
dfr import [flags] < archive.json

Flags:
  --conflict        Conflict policy: skip, overwrite, rename (default: skip)
  --dry-run         Show what would be imported without changes

Examples:
  dfr import < backup.json
  dfr import --conflict rename < external.json
  dfr import --dry-run < archive.json

Output (text):
  Importing from archive...
  - art-550e8400: imported (new)
  - art-7b3c9d12: skipped (exists)
  - art-abc12345: imported (new)

  Import complete: 2 imported, 1 skipped, 0 errors
```

### Corpus Info

#### `info` - Show corpus information

```bash
dfr info

Output (text):
  Research Corpus: My Project Research

  ID: corpus-xyz12345
  Artifacts: 42 (38 complete, 3 pending, 1 deleted)
  Links: 28
  Storage: .docforge/
  Created: 2026-01-01T09:00:00Z
  Modified: 2026-01-08T17:00:00Z
```

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | General error |
| 2 | Invalid arguments |
| 3 | Artifact not found |
| 4 | Storage error |
| 5 | Search error |
| 6 | Network/fetch error |

## Environment Variables

```bash
DOCFORGE_STORAGE    # Override default storage path
DOCFORGE_CONFIG     # Override default config path
DOCFORGE_FORMAT     # Default output format (json/text)
DOCFORGE_LOG_LEVEL  # Log level: debug, info, warn, error
OTEL_EXPORTER_OTLP_ENDPOINT  # OpenTelemetry collector endpoint
```

## Shell Completions

```bash
# Bash
dfr completion bash > /etc/bash_completion.d/dfr

# Zsh
dfr completion zsh > "${fpath[1]}/_dfr"

# Fish
dfr completion fish > ~/.config/fish/completions/dfr.fish
```
