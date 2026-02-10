---
description: Compare two versions of an artifact
handoffs:
  - label: View History
    agent: docforge.history
    prompt: Show full history
  - label: Get Version
    agent: docforge.get
    prompt: Get specific version
---

## User Input

```text
$ARGUMENTS
```

You **MUST** consider the user input before proceeding (if not empty).

## Outline

Compare two versions of a research artifact to see exactly what changed between them.

### Execution Steps

1. **Parse user input** to extract:
   - Artifact ID (required, format: `art-xxxxxxxx`)
   - From version number (required)
   - To version number (required)

2. **Build and execute the CLI command**:

   ```bash
   /home/john/workplace/docforge/bin/docforge-research diff <artifact-id> <from-version> <to-version>
   ```

3. **Display diff**:
   - Show unified diff format
   - Highlight additions and removals
   - Include metadata changes

### Input Formats

**Compare versions:**
```
/docforge.diff art-550e8400 1 2
```

**Compare to current:**
```
/docforge.diff art-550e8400 1 3
```

### Output Format

```
Diff: art-550e8400 v1 → v2

Metadata changes:
- confidence: medium → high
- tags: +security, +reviewed

Content diff:
@@ -45,3 +45,15 @@
 existing content...

+## Security Considerations
+
+When building CLI tools, consider:
+- Input validation
+- Secure credential storage
+- Environment variable handling

@@ -78,1 +90,1 @@
-Performance is acceptable.
+Performance meets production requirements (<100ms p99).

Actions:
- /docforge.get art-550e8400 --version 1 - View v1
- /docforge.get art-550e8400 --version 2 - View v2
- /docforge.history art-550e8400 - Full history
```

### Diff Legend

- Lines starting with `+` are additions
- Lines starting with `-` are removals
- Lines without prefix are context (unchanged)
- `@@` markers show line positions
