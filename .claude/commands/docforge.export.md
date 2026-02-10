---
description: Export research artifacts to a JSON archive for backup or sharing
handoffs:
  - label: Import Artifacts
    agent: docforge.import
    prompt: Import from archive
---

## User Input

```text
$ARGUMENTS
```

You **MUST** consider the user input before proceeding (if not empty).

## Outline

Export research artifacts to a JSON archive file. Useful for backup, sharing with team members, or migrating between projects.

### Execution Steps

1. **Parse user input** to extract:
   - Output file path (optional, defaults to stdout)
   - Specific artifact IDs to export (optional, defaults to all)
   - Include version history flag (optional)
   - Include links flag (optional)

2. **Build and execute the CLI command**:

   ```bash
   /home/john/workplace/docforge/bin/docforge-research export \
     [--output <file>] \
     [--ids <id1,id2,...>] \
     [--include-versions] \
     [--include-links]
   ```

3. **Report results**:
   - Number of artifacts exported
   - File size and location
   - What's included (versions, links)

### Input Formats

**Export all to file:**
```
/docforge.export --output backup.json
```

**Export with history:**
```
/docforge.export --output full-backup.json --include-versions --include-links
```

**Export specific artifacts:**
```
/docforge.export --ids art-550e8400,art-7b3c9d12 --output selected.json
```

### Examples

**Full backup:**
```bash
/docforge.export --output research-backup-2026-01-08.json --include-versions --include-links
```

**Share specific research:**
```bash
/docforge.export --ids art-550e8400 --output go-research.json
```

### Output Format

```
Export complete!

File: research-backup-2026-01-08.json
Size: 1.2 MB

Exported:
  Artifacts: 42
  Versions:  127 (included)
  Links:     28 (included)

Actions:
- /docforge.import --file <path> - Import to another project
- Share the JSON file with team members
```

### Archive Format

The export creates a JSON file containing:
```json
{
  "version": "1.0.0",
  "exportedAt": "2026-01-08T17:00:00Z",
  "artifacts": [...],
  "versions": {...},
  "links": [...],
  "metadata": {
    "artifactCount": 42,
    "includesVersions": true,
    "includesLinks": true
  }
}
```
