---
description: Import research artifacts from a JSON archive
handoffs:
  - label: View Info
    agent: docforge.info
    prompt: Show library info
  - label: Search Imported
    agent: docforge.search
    prompt: Search artifacts
---

## User Input

```text
$ARGUMENTS
```

You **MUST** consider the user input before proceeding (if not empty).

## Outline

Import research artifacts from a JSON archive file. Supports conflict resolution policies for handling duplicate IDs.

### Execution Steps

1. **Parse user input** to extract:
   - Input file path (required)
   - Conflict policy: `skip`, `overwrite`, or `rename` (default: skip)
   - Dry run flag (optional, preview without changes)
   - Include versions flag (optional)
   - Include links flag (optional)

2. **Build and execute the CLI command**:

   ```bash
   /home/john/workplace/docforge/bin/docforge-research import \
     --file <path> \
     [--conflict <policy>] \
     [--dry-run] \
     [--include-versions] \
     [--include-links]
   ```

3. **Report results**:
   - Number of artifacts imported
   - Conflicts encountered and resolution
   - ID mappings for renamed artifacts

### Conflict Policies

- **skip**: Skip artifacts that already exist (default)
- **overwrite**: Replace existing artifacts with imported ones
- **rename**: Create new artifacts with new IDs (original IDs preserved in metadata)

### Input Formats

**Basic import:**
```
/docforge.import --file backup.json
```

**Import with overwrite:**
```
/docforge.import --file colleague-research.json --conflict overwrite
```

**Preview import:**
```
/docforge.import --file external.json --dry-run
```

**Import with versioning:**
```
/docforge.import --file full-backup.json --include-versions --include-links
```

### Examples

**Import team research:**
```bash
/docforge.import --file team-research.json --conflict rename
```

**Restore from backup:**
```bash
/docforge.import --file backup-2026-01-01.json --conflict overwrite --include-versions
```

**Preview before import:**
```bash
/docforge.import --file external.json --dry-run
```

### Output Format

**Dry Run:**
```
Import preview (dry run - no changes made)

Would import:
  - art-550e8400: Go Best Practices (new)
  - art-7b3c9d12: API Standards (exists - would skip)
  - art-abc12345: Interview Notes (new)

Summary: 2 new, 1 skip, 0 overwrite

Run without --dry-run to apply changes.
```

**Actual Import:**
```
Import complete!

Imported:
  - art-550e8400: Go Best Practices (new)
  - art-abc12345: Interview Notes (new)

Skipped (already exist):
  - art-7b3c9d12: API Standards

Summary: 2 imported, 1 skipped, 0 errors

Search index rebuilt.

Actions:
- /docforge.info - View updated statistics
- /docforge.search - Find imported artifacts
```

**With Rename:**
```
Import complete!

ID Mappings (renamed to avoid conflicts):
  art-7b3c9d12 → art-new12345 (API Standards)

Use the new IDs to reference imported artifacts.
```
