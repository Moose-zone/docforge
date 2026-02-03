---
description: Update a research artifact (creates a version snapshot)
handoffs:
  - label: View History
    agent: docforge.history
    prompt: Show version history
  - label: Compare Versions
    agent: docforge.diff
    prompt: Compare versions
---

## User Input

```text
$ARGUMENTS
```

You **MUST** consider the user input before proceeding (if not empty).

## Outline

Update an existing research artifact. Each update creates a version snapshot for tracking changes over time.

### Execution Steps

1. **Parse user input** to extract:
   - Artifact ID (required, format: `art-xxxxxxxx`)
   - New title (optional)
   - New content (optional)
   - New confidence level (optional)
   - Tags to add/remove (optional)
   - Change reason/summary (recommended)

2. **Build and execute the CLI command**:

   ```bash
   /home/john/workplace/docforge/bin/docforge-research update <artifact-id> \
     [--title "<new-title>"] \
     [--content "<new-content>"] \
     [--confidence <level>] \
     [--tags "<new-tags>"] \
     [--reason "<change-summary>"]
   ```

3. **Report results**:
   - Show new version number
   - List changed fields
   - Note any linked documents that now have drift

### Input Formats

**Update title:**
```
/docforge.update art-550e8400 --title "Updated Title"
```

**Update content with reason:**
```
/docforge.update art-550e8400 --content "New content..." --reason "Added Q4 data"
```

**Update confidence and tags:**
```
/docforge.update art-550e8400 --confidence high --tags "verified,reviewed"
```

### Examples

**Add new information:**
```bash
/docforge.update art-550e8400 --content "Updated with latest findings..." --reason "Added 2026 research data"
```

**Upgrade confidence after review:**
```bash
/docforge.update art-550e8400 --confidence high --reason "Verified by team lead"
```

### Output Format

```
Updated artifact: art-550e8400
New version: 3

Changes:
- content: updated
- confidence: medium → high

Change reason: Verified by team lead

Linked documents affected:
- doc-123 / ## Technical Approach (drift detected)

Actions:
- /docforge.history art-550e8400 - View all versions
- /docforge.diff art-550e8400 2 3 - Compare with previous
- /docforge.links --artifact art-550e8400 - View all links
```

### Drift Detection

When an artifact is updated, any documents linked to it will show "drift" status, indicating the source material has changed since the link was created. This helps maintain document accuracy.
