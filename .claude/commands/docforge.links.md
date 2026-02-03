---
description: Show all links for an artifact or document
handoffs:
  - label: Get Artifact
    agent: docforge.get
    prompt: View artifact details
  - label: Unlink
    agent: docforge.unlink
    prompt: Remove a link
---

## User Input

```text
$ARGUMENTS
```

You **MUST** consider the user input before proceeding (if not empty).

## Outline

Display all lineage links for an artifact or document. Shows bidirectional relationships and drift status.

### Execution Steps

1. **Parse user input** to extract:
   - Artifact ID (with `--artifact` flag)
   - Document ID (with `--doc` flag)
   - At least one must be provided

2. **Build and execute the CLI command**:

   ```bash
   /home/john/workplace/docforge/bin/docforge-research links \
     [--artifact <artifact-id>] \
     [--doc <document-id>]
   ```

3. **Display results**:
   - List all matching links
   - Show drift status for each link
   - Indicate deleted artifacts

### Input Formats

**Links for an artifact:**
```
/docforge.links --artifact art-550e8400
```

**Links for a document:**
```
/docforge.links --doc design-doc-v2
```

### Output Format

**Artifact Links:**
```
Links for artifact: art-550e8400 (Go Best Practices)
Current version: 3

1. [lnk-a1b2c3d4] → design-doc-v2 / ## Technical Approach
   Type: supports | Linked at version: 2
   Status: DRIFT (artifact updated since link)

2. [lnk-e5f6g7h8] → quarterly-report / ## Market Analysis
   Type: supports | Linked at version: 3
   Status: current

Actions:
- /docforge.unlink lnk-a1b2c3d4 - Remove a link
- /docforge.update art-550e8400 - Update artifact (will cause drift)
```

**Document Links:**
```
Links for document: design-doc-v2

1. [lnk-a1b2c3d4] ← art-550e8400 (Go Best Practices)
   Section: ## Technical Approach
   Type: supports | Artifact version: 3
   Status: DRIFT - artifact updated since link

2. [lnk-i9j0k1l2] ← art-7b3c9d12 (API Standards)
   Section: ## API Design
   Type: supports | Artifact version: 1
   Status: current

3. [lnk-m3n4o5p6] ← art-deleted01 (Removed Article)
   Section: ## Background
   Type: related
   Status: SOURCE DELETED

Drift Summary: 1 link with drift, 1 deleted source

Actions:
- /docforge.get art-550e8400 - View drifted artifact
- /docforge.diff art-550e8400 2 3 - See what changed
```

### Drift Status Values

- **current**: Artifact version matches the linked version
- **DRIFT**: Artifact has been updated since the link was created
- **SOURCE DELETED**: The linked artifact has been soft-deleted
