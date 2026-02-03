---
description: Show version history for an artifact
handoffs:
  - label: Compare Versions
    agent: docforge.diff
    prompt: Compare versions
  - label: Get Specific Version
    agent: docforge.get
    prompt: Get version
---

## User Input

```text
$ARGUMENTS
```

You **MUST** consider the user input before proceeding (if not empty).

## Outline

Display the complete version history for a research artifact, showing all changes over time.

### Execution Steps

1. **Parse user input** to extract:
   - Artifact ID (required, format: `art-xxxxxxxx`)
   - Limit (optional, number of versions to show)

2. **Build and execute the CLI command**:

   ```bash
   /home/john/workplace/docforge/bin/docforge-research history <artifact-id> \
     [--limit <n>]
   ```

3. **Display history**:
   - List all versions with timestamps
   - Show change reasons
   - Highlight current version

### Input Formats

**Full history:**
```
/docforge.history art-550e8400
```

**Limited history:**
```
/docforge.history art-550e8400 --limit 5
```

### Output Format

```
Version history for: art-550e8400 (Go Best Practices)
Current version: 3

v3 (current) - 2026-01-08T14:45:00Z
   Reason: Added security section
   Changes: content, tags

v2 - 2026-01-08T12:00:00Z
   Reason: Fixed formatting issues
   Changes: content

v1 - 2026-01-08T10:30:00Z
   Reason: Initial capture
   Changes: (created)

Actions:
- /docforge.get art-550e8400 --version 2 - View specific version
- /docforge.diff art-550e8400 1 3 - Compare versions
```

### Version Information

Each version captures:
- Complete content snapshot
- All metadata at that point in time
- Change reason (if provided)
- Timestamp of the change
