package search

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"

	"github.com/jeremybumsted/scholar/db"
	"github.com/jeremybumsted/scholar/embeddings"
)

// SearchResult represents a search result with similarity score
type SearchResult struct {
	ID         string   `json:"id"`
	Context    string   `json:"context"`
	Reference  string   `json:"reference"`
	Tags       []string `json:"tags"`
	Similarity float32  `json:"similarity"`
}

type EmbeddingGenerator interface {
	Generate(text string) ([]float32, error)
}

type DataLister interface {
	All() ([]db.Entry, error)
	Close() error
}

type SearchCmd struct {
	Query string `arg:"" help:"Query to search for"`
	Limit int    `short:"l" default:"9" help:"Maximum number of results to return"`

	// Dependencies (injected for testing, defaults used in production)
	DB       DataLister         `kong:"-"`
	Embedder EmbeddingGenerator `kong:"-"`
}

func (c *SearchCmd) Run() error {
	if c.Query == "" {
		return fmt.Errorf("query is required")
	}

	if c.Limit <= 0 {
		c.Limit = 9
	}

	// Initialize database
	database := c.DB
	if database == nil {
		d, err := db.New()
		if err != nil {
			return fmt.Errorf("failed to initialize database: %w", err)
		}
		defer d.Close()
		database = d
	}

	// Generate embedding for query
	embedder := c.Embedder
	if embedder == nil {
		embedder = embeddings.New("", "")
	}
	queryEmbedding, err := embedder.Generate(c.Query)
	if err != nil {
		return fmt.Errorf("failed to generate query embedding: %w", err)
	}

	// Retrieve all entries
	entries, err := database.All()
	if err != nil {
		return fmt.Errorf("failed to retrieve entries: %w", err)
	}

	// Calculate similarity scores
	var results []SearchResult
	for _, entry := range entries {
		similarity := cosineSimilarity(queryEmbedding, entry.Embedding)
		results = append(results, SearchResult{
			ID:         entry.ID,
			Context:    entry.Context,
			Reference:  entry.Reference,
			Tags:       entry.Tags,
			Similarity: similarity,
		})
	}

	// Sort by similarity (descending)
	sort.Slice(results, func(i, j int) bool {
		return results[i].Similarity > results[j].Similarity
	})

	// Limit results
	if len(results) > c.Limit {
		results = results[:c.Limit]
	}

	// Output as JSON
	jsonBytes, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal output: %w", err)
	}

	fmt.Println(string(jsonBytes))
	return nil
}

// cosineSimilarity calculates the cosine similarity between two vectors
func cosineSimilarity(a, b []float32) float32 {
	if len(a) != len(b) {
		return 0
	}

	var dotProduct float32
	var normA float32
	var normB float32

	for i := range a {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (float32(math.Sqrt(float64(normA))) * float32(math.Sqrt(float64(normB))))
}
