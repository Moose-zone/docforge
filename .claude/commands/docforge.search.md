---
description: Search for research artifacts by keywords, tags, confidence, and filters
handoffs:
  - label: Get Artifact
    agent: docforge.get
    prompt: Get artifact details for...
  - label: Link to Document
    agent: docforge.link
    prompt: Link artifact to document section
---

## User Input

```text
$ARGUMENTS
```

You **MUST** consider the user input before proceeding (if not empty).

## Outline

Search the docforge research library for artifacts matching your criteria. Supports full-text search, tag filtering, confidence levels, and date ranges.

### Execution Steps

1. **Parse user input** to extract:
   - Query string (keywords to search)
   - Confidence filter: `high`, `medium`, `low`
   - Source type filter: `web`, `document`, `interview`, `observation`
   - Tags filter (comma-separated, AND logic)
   - Date range: `--from` and `--to` (YYYY-MM-DD)
   - Limit: maximum results (default: 20)
   - Sort: `relevance`, `date`, `title`

2. **Build and execute the CLI command**:

   ```bash
   /home/john/workplace/docforge/bin/docforge-research search "<query>" \
     [--confidence <level>] \
     [--source-type <type>] \
     [--tags "<tags>"] \
     [--from <date>] \
     [--to <date>] \
     [--limit <n>] \
     [--sort <field>]
   ```

3. **Display results**:
   - Show total matches found
   - List artifacts with ID, title, score, tags, confidence, and date
   - Suggest next actions for top results

### Input Formats

**Simple keyword search:**
```
/docforge.search error handling
```

**Filtered search:**
```
/docforge.search api design --confidence high --tags architecture
```

**Tag-only listing:**
```
/docforge.search --tags important,verified
```

**Date range:**
```
/docforge.search kubernetes --from 2026-01-01 --to 2026-01-31
```

### Examples

**Find high-confidence Go articles:**
```bash
/docforge.search "go best practices" --confidence high
```

**List all interview artifacts:**
```bash
/docforge.search --source-type interview
```

**Recent API-related research:**
```bash
/docforge.search api --from 2026-01-01 --sort date
```

### Output Format

```
Found <n> results for "<query>"

1. [art-xxxxxxxx] <Title> (score: 0.95)
   Tags: tag1, tag2
   Confidence: high | Source: web | Retrieved: 2026-01-08

2. [art-yyyyyyyy] <Title> (score: 0.82)
   Tags: tag3
   Confidence: medium | Source: interview | Retrieved: 2026-01-07

...

Actions:
- /docforge.get art-xxxxxxxx - View full artifact
- /docforge.link art-xxxxxxxx --doc <doc-id> - Link to document
```

### No Results

If no results are found:
- Suggest broadening the search query
- Recommend removing filters
- Offer to create a new artifact with `/docforge.create`
