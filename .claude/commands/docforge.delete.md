---
description: Soft-delete a research artifact (preserves lineage)
handoffs:
  - label: View Links
    agent: docforge.links
    prompt: Check affected links
  - label: Search Artifacts
    agent: docforge.search
    prompt: Find alternatives
---

## User Input

```text
$ARGUMENTS
```

You **MUST** consider the user input before proceeding (if not empty).

## Outline

Soft-delete a research artifact. The artifact is marked as deleted but preserved for lineage tracking. Any document links will show "source deleted" status.

### Execution Steps

1. **Parse user input** to extract:
   - Artifact ID (required, format: `art-xxxxxxxx`)

2. **Build and execute the CLI command**:

   ```bash
   /home/john/workplace/docforge/bin/docforge-research delete <artifact-id>
   ```

3. **Report results**:
   - Confirm deletion
   - List affected document links
   - Note that artifact is preserved for lineage

### Input Format

```
/docforge.delete art-550e8400
```

### Output Format

```
Deleted artifact: art-550e8400

Title: Go Best Practices
Status: complete → deleted

Affected links (will show "source deleted"):
  - lnk-a1b2c3d4 → design-doc-v2 / ## Technical Approach
  - lnk-e5f6g7h8 → quarterly-report / ## Market Analysis

Note: Artifact preserved for lineage tracking.
      Document links remain intact but marked as deleted source.

Actions:
- /docforge.links --doc design-doc-v2 - View affected document
- /docforge.search - Find replacement artifacts
```

### Soft Delete Behavior

- Artifact marked as `deleted` status
- Version history preserved
- Document links preserved (show "source deleted")
- Artifact excluded from search results by default
- Can be included in search with `--status deleted`
