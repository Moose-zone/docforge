---
description: Initialize the research library in the current directory
handoffs:
  - label: Create Artifact
    agent: docforge.create
    prompt: Create first artifact
  - label: View Info
    agent: docforge.info
    prompt: Show library info
---

## User Input

```text
$ARGUMENTS
```

You **MUST** consider the user input before proceeding (if not empty).

## Outline

Initialize a new docforge research library in the current directory. Creates the `.docforge/` storage structure.

### Execution Steps

1. **Execute the CLI command**:

   ```bash
   /home/john/workplace/docforge/bin/docforge-research init
   ```

2. **Report results**:
   - Confirm initialization
   - Show storage location
   - Suggest next steps

### Input Format

```
/docforge.init
```

### Output Format

```
Initialized research library!

Storage: .docforge/
  ├── artifacts/   (research artifacts)
  ├── links/       (document links)
  └── index/       (search index)

Next steps:
- /docforge.create - Create your first artifact
- /docforge.info - View library status
```

### Already Initialized

If the library already exists:
```
Research library already initialized at .docforge/

Current status:
  Artifacts: 42
  Links: 28

Use /docforge.info for full statistics.
```

### Storage Location

The library is created in `.docforge/` in the current working directory. This location is git-friendly and can be committed for team collaboration.
