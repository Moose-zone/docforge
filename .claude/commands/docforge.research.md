---
description: Research a topic or problem using AI and automatically generate research artifacts
handoffs:
  - label: Search Existing
    agent: docforge.search
    prompt: Search for existing artifacts about...
  - label: View Artifact
    agent: docforge.get
    prompt: Get artifact details for...
  - label: Link Artifacts
    agent: docforge.link
    prompt: Link artifacts to document...
---

## User Input

```text
$ARGUMENTS
```

You **MUST** consider the user input before proceeding (if not empty).

## Outline

Research a topic, problem, or question using AI capabilities and automatically create research artifacts for each significant finding. This workflow combines web search, knowledge synthesis, and artifact generation into a managed process.

### Execution Steps

1. **Parse the research request** to identify:
   - Primary topic or question
   - Scope constraints (if specified)
   - Desired depth: `quick` (3-5 artifacts), `standard` (5-8 artifacts), `deep` (8-12+ artifacts)
   - Focus areas or subtopics (if specified)
   - Tags to apply to all generated artifacts

2. **Check library initialization**:
   ```bash
   /home/john/workplace/docforge/bin/docforge-research info
   ```
   If not initialized, run init first:
   ```bash
   /home/john/workplace/docforge/bin/docforge-research init
   ```

3. **Search for existing artifacts** on this topic to avoid duplication:
   ```bash
   /home/john/workplace/docforge/bin/docforge-research search "<topic keywords>" --output json
   ```

4. **Conduct AI-assisted research**:
   - Use WebSearch tool to find authoritative sources on the topic
   - Synthesize findings from multiple sources
   - Identify key subtopics, facts, and insights
   - Organize findings into discrete, reusable artifacts

5. **For each significant finding, create an artifact**:
   ```bash
   /home/john/workplace/docforge/bin/docforge-research create \
     --title "<finding title>" \
     --source-type observation \
     --content "<synthesized content>" \
     --confidence <level based on source quality> \
     --tags "<topic>,<subtopic>,research,ai-generated"
   ```

   **Confidence assignment rules:**
   - `high`: Multiple authoritative sources agree, well-established facts
   - `medium`: Single authoritative source, or general consensus
   - `low`: Emerging information, single source, or inference

6. **Report research summary**:
   - Total artifacts created
   - Topics covered
   - Confidence distribution
   - Sources consulted
   - Suggestions for follow-up research

### Input Formats

**Simple topic:**
```
/docforge.research GraphQL vs REST API design
```

**With depth:**
```
/docforge.research --deep Kubernetes networking internals
```

**With focus areas:**
```
/docforge.research OAuth 2.0 security --focus "token storage, PKCE, refresh tokens"
```

**With tags:**
```
/docforge.research Go error handling best practices --tags backend,go,errors
```

### Research Depth Levels

| Depth | Artifacts | Description |
|-------|-----------|-------------|
| `quick` | 3-5 | High-level overview, key concepts only |
| `standard` | 5-8 | Balanced coverage with subtopics (default) |
| `deep` | 8-12+ | Comprehensive coverage, edge cases, alternatives |

### Artifact Structure Guidelines

Each artifact should be:
- **Focused**: One concept, fact, or finding per artifact
- **Self-contained**: Understandable without other artifacts
- **Reusable**: Applicable to multiple documents
- **Attributed**: Clear about source and confidence level

**Good artifact titles:**
- "GraphQL Schema Design: Nullability Best Practices"
- "REST API Versioning: URL vs Header Approaches"
- "OAuth 2.0 PKCE Flow: Implementation Requirements"

**Avoid:**
- "GraphQL Notes" (too vague)
- "Everything about REST" (too broad)
- "Point 3" (not self-contained)

### Output Format

```
Research Session: <topic>
========================
Depth: standard
Existing artifacts found: 2

Researching...

Created 6 new artifacts:

1. [art-abc12345] "GraphQL vs REST: Query Flexibility Comparison"
   Confidence: high | Tags: api, graphql, rest, research

2. [art-def67890] "REST API: Caching Advantages with HTTP"
   Confidence: high | Tags: api, rest, caching, research

3. [art-ghi11111] "GraphQL: N+1 Query Problem and Solutions"
   Confidence: medium | Tags: api, graphql, performance, research

... (additional artifacts)

Summary:
- Artifacts created: 6
- High confidence: 3
- Medium confidence: 2
- Low confidence: 1
- Topics covered: query flexibility, caching, performance, tooling, learning curve, use cases

Sources consulted:
- graphql.org documentation
- REST API design guidelines (various)
- Industry blog posts and case studies

Suggested follow-up:
- /docforge.search graphql --confidence high (find high-confidence GraphQL artifacts)
- /docforge.research --deep GraphQL performance optimization
- /docforge.link art-abc12345 --doc <your-doc> (link to your document)
```

### Error Handling

- If no useful information found: Report and suggest refining the query
- If web search unavailable: Use internal knowledge with `low` confidence
- If artifact creation fails: Log error, continue with remaining findings
- Always report partial progress if interrupted

### Research Quality Standards

1. **Verify across sources**: Cross-reference key facts
2. **Note uncertainty**: Use lower confidence for contested claims
3. **Cite specifics**: Include version numbers, dates when relevant
4. **Stay current**: Prefer recent sources for fast-moving topics
5. **Avoid duplication**: Check existing artifacts before creating new ones
