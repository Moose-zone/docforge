---
description: Retrieve and display a research artifact by ID
handoffs:
  - label: Update Artifact
    agent: docforge.update
    prompt: Update this artifact...
  - label: View History
    agent: docforge.history
    prompt: Show version history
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

Retrieve and display the full details of a research artifact, including its content, metadata, and provenance information.

### Execution Steps

1. **Parse user input** to extract:
   - Artifact ID (required, format: `art-xxxxxxxx`)
   - Version number (optional, for viewing specific version)

2. **Build and execute the CLI command**:

   ```bash
   /home/john/workplace/docforge/bin/docforge-research get <artifact-id> \
     [--version <n>]
   ```

3. **Display the artifact**:
   - Full metadata (ID, title, version, status, confidence)
   - Source reference with provenance
   - Tags and timestamps
   - Full content

### Input Formats

**By ID:**
```
/docforge.get art-550e8400
```

**Specific version:**
```
/docforge.get art-550e8400 --version 2
```

### Output Format

```
Artifact: art-550e8400
=======================

Title:      Go Best Practices
Version:    3 (current)
Status:     complete
Confidence: high
Tags:       go, best-practices, error-handling

Source:     https://go.dev/doc/effective_go
Type:       web
Retrieved:  2026-01-08T10:30:00Z

Created:    2026-01-08T10:30:00Z
Updated:    2026-01-08T14:45:00Z

Content:
---------
[Full artifact content displayed here...]

Actions:
- /docforge.update art-550e8400 - Update this artifact
- /docforge.history art-550e8400 - View version history
- /docforge.link art-550e8400 --doc <doc-id> - Link to document
- /docforge.diff art-550e8400 1 3 - Compare versions
```

### Error Handling

- If artifact ID is not found, suggest searching with `/docforge.search`
- If version doesn't exist, show available versions with `/docforge.history`
- If artifact is deleted, show deleted status and suggest alternatives
