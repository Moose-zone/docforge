---
description: Create a new research artifact from a source (URL, file, or manual content)
handoffs:
  - label: Search Artifacts
    agent: docforge.search
    prompt: Search for artifacts related to...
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

Create a research artifact in the docforge research library. This command captures information from various sources with full provenance tracking.

### Execution Steps

1. **Parse user input** to extract:
   - Title (required)
   - Source type: `web`, `document`, `interview`, or `observation`
   - Source URL or file path (if applicable)
   - Content (if provided directly)
   - Confidence level: `high`, `medium`, or `low` (default: medium)
   - Tags (comma-separated)

2. **Validate inputs**:
   - Title must be provided
   - Source type must be valid
   - If source type is `web`, a URL should be provided
   - If source type is `document`, a file path should be provided

3. **Build and execute the CLI command**:

   ```bash
   /home/john/workplace/docforge/bin/docforge-research create \
     --title "<title>" \
     --source-type <type> \
     [--url "<url>"] \
     [--file "<path>"] \
     [--content "<content>"] \
     [--confidence <level>] \
     [--tags "<tags>"]
   ```

4. **Report results**:
   - Display the created artifact ID
   - Show artifact details (title, status, confidence, tags)
   - Suggest next actions (search, link, get)

### Input Formats

The user can provide input in various formats:

**Natural language:**
```
Create an artifact titled "Go Best Practices" from https://go.dev/doc/effective_go with high confidence and tags go, best-practices
```

**Structured:**
```
title: Go Best Practices
source: https://go.dev/doc/effective_go
type: web
confidence: high
tags: go, best-practices
```

**Quick format:**
```
"My Interview Notes" --type interview --confidence high
```

### Examples

**Web source:**
```bash
/docforge.create "Go Error Handling" from https://go.dev/blog/error-handling-and-go --confidence high --tags go,errors
```

**Manual content:**
```bash
/docforge.create "User Interview - Jan 8" --type interview --content "Key finding: users prefer dark mode"
```

**Document source:**
```bash
/docforge.create "API Specification" --type document --file ./docs/api-spec.md --tags api,spec
```

### Error Handling

- If the library is not initialized, suggest running `docforge-research init`
- If content fetch fails for web sources, the artifact is created with `pending` status
- Report validation errors clearly with guidance on how to fix

### Output Format

On success, display:
```
Created artifact: art-<id>
Title: <title>
Status: complete|pending
Confidence: high|medium|low
Tags: <tags>
Source: <source> (<type>)

Next steps:
- /docforge.search <query> - Find related artifacts
- /docforge.link art-<id> --doc <doc-id> - Link to a document
- /docforge.get art-<id> - View full artifact
```
