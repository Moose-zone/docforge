---
description: Link a research artifact to a document section for lineage tracking
handoffs:
  - label: View Links
    agent: docforge.links
    prompt: Show all links
  - label: Get Artifact
    agent: docforge.get
    prompt: View the artifact
---

## User Input

```text
$ARGUMENTS
```

You **MUST** consider the user input before proceeding (if not empty).

## Outline

Create a bidirectional link between a research artifact and a document section. This enables lineage tracking and drift detection when the artifact is updated.

### Execution Steps

1. **Parse user input** to extract:
   - Artifact ID (required, format: `art-xxxxxxxx`)
   - Document ID (required)
   - Section reference (optional, e.g., `## Technical Approach`)
   - Link type: `supports`, `contradicts`, or `related` (default: supports)
   - Notes (optional)

2. **Build and execute the CLI command**:

   ```bash
   /home/john/workplace/docforge/bin/docforge-research link <artifact-id> \
     --doc "<document-id>" \
     [--section "<section-ref>"] \
     [--type <link-type>] \
     [--notes "<notes>"]
   ```

3. **Report results**:
   - Show created link ID
   - Display link details
   - Note artifact version captured

### Link Types

- **supports**: The artifact provides evidence supporting the document's claims
- **contradicts**: The artifact provides evidence that contradicts the document
- **related**: General relationship without specific evidential meaning

### Input Formats

**Basic link:**
```
/docforge.link art-550e8400 --doc design-doc-v2
```

**Link to specific section:**
```
/docforge.link art-550e8400 --doc design-doc-v2 --section "## Error Handling"
```

**Link with type and notes:**
```
/docforge.link art-550e8400 --doc design-doc-v2 --section "## Performance" --type supports --notes "Benchmark data"
```

### Examples

**Link research to support a claim:**
```bash
/docforge.link art-550e8400 --doc quarterly-report --section "## Market Analysis" --type supports
```

**Link contradicting evidence:**
```bash
/docforge.link art-7b3c9d12 --doc proposal --section "## Cost Estimate" --type contradicts --notes "Updated pricing differs"
```

### Output Format

```
Created link: lnk-a1b2c3d4

Artifact: art-550e8400 (Go Best Practices)
  → Document: quarterly-report
  → Section: ## Market Analysis
  → Type: supports
  → Artifact Version: 3

Notes: Benchmark data

Drift Status: none (artifact is current)

Actions:
- /docforge.links --doc quarterly-report - View all document links
- /docforge.links --artifact art-550e8400 - View artifact's links
- /docforge.unlink lnk-a1b2c3d4 - Remove this link
```

### Drift Detection

When you update an artifact, all linked documents will show "drift" status. This helps you:
- Know which documents may need review
- Track which claims are based on outdated research
- Maintain document accuracy over time
