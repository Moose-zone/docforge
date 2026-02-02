---
description: Show research library statistics and corpus information
handoffs:
  - label: Search Artifacts
    agent: docforge.search
    prompt: Search for artifacts
  - label: Create Artifact
    agent: docforge.create
    prompt: Create new artifact
---

## User Input

```text
$ARGUMENTS
```

You **MUST** consider the user input before proceeding (if not empty).

## Outline

Display statistics and information about the research library, including artifact counts, source types, confidence breakdown, and drift status.

### Execution Steps

1. **Execute the CLI command**:

   ```bash
   /home/john/workplace/docforge/bin/docforge-research info
   ```

2. **Display corpus information**:
   - Total artifact counts
   - Status breakdown (complete, pending, deleted)
   - Source type distribution
   - Confidence level distribution
   - Link and version statistics
   - Drift warnings

### Output Format

```
Research Library Info
=====================
Storage: .docforge

Artifacts
  Total:     42
  Complete:  38
  Pending:   3
  Deleted:   1

By Source Type
  web:         25
  document:    10
  interview:    5
  observation:  2

By Confidence
  high:        15
  medium:      22
  low:          5

Versions & Links
  Versions:  127
  Links:     28
  With Drift: 3

Timeline
  Oldest:    2026-01-01
  Newest:    2026-01-08

Actions:
- /docforge.search - Find artifacts
- /docforge.create - Add new artifact
- /docforge.links --doc <id> - Check document drift
```

### Drift Warnings

If there are links with drift, the output will highlight this:
```
Versions & Links
  Links:     28
  With Drift: 3 (review recommended)
```

Use `/docforge.links` to identify which specific links have drift.
