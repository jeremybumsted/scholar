---
name: scholar-reference
description: "Stores Context Card summaries with references to actual content in Scholar. Use when agent skills need to create indexed, searchable references for RAG lookups."
---

# Scholar Reference Skill

Provides utilities for agent skills to store and retrieve references in Scholar, enabling semantic search over locally-stored or remote content.

## Use Cases

- Store Notion page summaries with references to full pages
- Index markdown files with pointers to actual content
- Create searchable Context Cards for API docs, code examples, or task documentation
- Build knowledge bases that agent skills can query for RAG

## Core Workflows

### Store a Reference

Store Context Cards with a pointer to actual content:

```bash
scholar store --reference="https://notion.so/page-id" "Summary of the content"

scholar store --reference="/path/to/document.md" --tags=programming --tags=go "Go context or summary"

scholar store --reference="task:T-abc123#section" "Task reference with relevant context"
```

Returns the UUID of the stored entry for later retrieval.

### Search for Relevant Context

Find entries by semantic similarity:

```bash
scholar search "your query" --limit=5
```

Returns top N results ranked by cosine similarity, including references. Agent skills use the reference to fetch full content.

### Retrieve Stored Entry

Get Context Cards and reference by ID:

```bash
scholar get <uuid>
```

Returns JSON with context (Context Card), reference, tags, and created_at timestamp.

## Reference Formats

Scholar supports flexible reference formats:

- **URLs**: `https://notion.so/page-123abc`, `https://github.com/user/repo/blob/main/file.md`
- **File paths**: `/home/user/notes/go-guide.md`, `./relative/path/to/file.txt`
- **Task IDs**: `task:T-abc123`, `task:T-abc123#section`
- **Custom schemes**: `notion://page/abc123`, `github://owner/repo/file`
- **Any pointer**: Document whatever format makes sense for your use case

The reference is opaque to Scholar—it's purely a pointer for agent skills to use when fetching full context.

## Implementation Pattern for Agent Skills

```go
// 1. Store context with reference
id, err := StoreReference(
    "Summary of the content",
    "https://notion.so/page-id",
    []string{"tag1", "tag2"},
)
// id can be stored for direct retrieval later

// 2. Search Scholar for relevant context
results, err := SearchReferences("your query", 5)
for _, result := range results {
    // result.Reference tells you where full content is
    fullContext := FetchFromReference(result.Reference)
    // Use fullContext in your RAG pipeline
}

// 3. Get stored entry by ID (if you have it)
entry, err := GetReference(id)
// entry.Context has Context Card content
// entry.Reference has pointer to actual content
```

## CLI Commands

All commands use the `scholar` binary. Ensure Ollama is running with the `embeddinggemma` model at `http://localhost:11434`.

### store

```bash
scholar store [CONTEXT] --reference=REF [--tags=TAG1 --tags=TAG2]
```

- **CONTEXT** (optional): Context Card to store. If omitted, reads from stdin.
- **--reference** (required): Pointer to actual content.
- **--tags** (optional, repeatable): Associate tags with the entry.

Returns UUID of stored entry.

### get

```bash
scholar get <ID>
```

Retrieve entry by UUID. Returns JSON with context, reference, tags, created_at.

### search

```bash
scholar search <QUERY> [--limit=N]
```

Search by semantic similarity. Returns top N results (default: 9) ranked by cosine similarity, includes references.

## Database

Scholar stores entries in `~/.scholar/data.db`:

- **id**: UUID primary key
- **context**: Context Card/summary (indexed for search)
- **reference**: Pointer to actual content (any string format)
- **embedding**: Vector embedding from Ollama (JSON array)
- **tags**: Associated metadata tags (JSON array)
- **created_at**: Timestamp

## Prerequisites

- Scholar CLI binary (`scholar`) in PATH
- Ollama running at `http://localhost:11434` with `embeddinggemma` model
- SQLite3 (built into most systems)

## Typical Agent Skill Integration

Agent skills that need RAG should:

1. **Store phase** (one-time setup): Call `scholar store` with Context Card + reference
2. **Query phase** (runtime): Call `scholar search` to find relevant Context Cards
3. **Fetch phase** (runtime): Use reference from search results to get full content from actual source (Notion API, file system, etc.)

This pattern keeps Scholar lightweight—it stores only summarized Context Cards, leaving actual content with its original source.
