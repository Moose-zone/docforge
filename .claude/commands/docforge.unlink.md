---
description: Remove a link between an artifact and document
handoffs:
  - label: View Links
    agent: docforge.links
    prompt: Show remaining links
---

## User Input

```text
$ARGUMENTS
```

You **MUST** consider the user input before proceeding (if not empty).

## Outline

Remove a link between a research artifact and a document section.

### Execution Steps

1. **Parse user input** to extract:
   - Link ID (required, format: `lnk-xxxxxxxx`)

2. **Build and execute the CLI command**:

   ```bash
   /home/john/workplace/docforge/bin/docforge-research unlink <link-id>
   ```

3. **Report results**:
   - Confirm link removal
   - Show what was unlinked

### Input Format

```
/docforge.unlink lnk-a1b2c3d4
```

### Output Format

```
Removed link: lnk-a1b2c3d4

Was linking:
  Artifact: art-550e8400 (Go Best Practices)
  Document: design-doc-v2
  Section:  ## Technical Approach
  Type:     supports

Actions:
- /docforge.links --doc design-doc-v2 - View remaining links
- /docforge.link art-550e8400 --doc <id> - Create new link
```

### Finding Link IDs

Use `/docforge.links` to find link IDs:
- `/docforge.links --artifact art-550e8400` - Links from an artifact
- `/docforge.links --doc design-doc-v2` - Links to a document
