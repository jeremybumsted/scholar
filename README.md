# Scholar

A metadata indexing CLI for agent skills. Stores queryable front matter and references to actual context, enabling semantic search over locally-stored or remote content.

**Use case**: Instead of storing full documents, store summaries with pointers to the actual content (Notion pages, files, task IDs, URLs, etc.). Agent skills can search Scholar to find relevant front matter, then fetch the full context via the reference.

## Prerequisites

- Go 1.25.3+
- Ollama with `embeddinggemma` model (default setup expects `http://localhost:11434`)
- SQLite3 (built into most systems)

## Usage

### Store Front Matter

Store a summary and reference to the actual content:

```bash
echo "Summary of the content" | ./scholar store --reference="https://notion.so/page-id"

# With tags:
echo "Go quick reference" | ./scholar store \
  --reference="/home/notes/go-guide.md" \
  --tags=programming --tags=languages
```

Supports any reference format:
- URLs: `https://notion.so/page-123abc`
- File paths: `/path/to/document.md`
- Task IDs: `task:T-abc123#section`
- Custom schemes: `notion://page/abc123`

Returns the UUID of the stored entry.

### Get Front Matter and Reference

Retrieve stored front matter and reference by ID:

```bash
./scholar get <id>
```

Returns JSON with front matter, reference, tags, and metadata. Agent skill uses reference to fetch actual content.

### Search

Search for similar front matter using semantic similarity:

```bash
./scholar search "your query"

# With limit:
./scholar search "your query" --limit=5
```

Returns top N results ranked by cosine similarity, including references.

## Architecture

- **db/db.go**: SQLite database operations (store, retrieve, list)
- **embeddings/ollama.go**: Ollama HTTP client for vector embeddings
- **cmd_store.go**: Store command
- **cmd_get.go**: Get command
- **cmd_search.go**: Search with cosine similarity

## Database Schema

Data in `~/.scholar/data.db`:

- `id`: UUID primary key
- `context`: Front matter/summary (queryable)
- `reference`: Pointer to actual content
- `embedding`: Vector embedding as JSON array
- `tags`: Associated tags as JSON array
- `created_at`: Timestamp

## Agent Skill Example

```go
// 1. Search Scholar
results := Scholar.Search("topic query", limit: 5)

// 2. For each result, fetch full context
for result := range results {
    fullContext := FetchFromReference(result.Reference)
    // Use fullContext in RAG
}
```
