package store

import (
	"fmt"
	"io"
	"os"

	"github.com/google/uuid"
	"github.com/jeremybumsted/scholar/db"
	"github.com/jeremybumsted/scholar/embeddings"
)

type EmbeddingGenerator interface {
	Generate(text string) ([]float32, error)
}

type DataStore interface {
	Store(id, context, reference string, embedding []float32, tags []string) error
	Close() error
}

type StoreCmd struct {
	Context   string   `help:"Context to store (reads from stdin if not provided)"`
	Reference string   `short:"r" help:"Optional reference URL or identifier"`
	Tags      []string `short:"t" help:"Optional tags to associate with the context"`

	// Dependencies (injected for testing, defaults used in production)
	DB        DataStore          `kong:"-"`
	Embedder  EmbeddingGenerator `kong:"-"`
	IDFunc    func() string      `kong:"-"`
	Stdin     io.Reader          `kong:"-"`
}

func (c *StoreCmd) Run() error {
	// Read context from stdin if not provided
	var context string
	if c.Context == "" {
		stdin := c.Stdin
		if stdin == nil {
			stdin = os.Stdin
		}
		data, err := io.ReadAll(stdin)
		if err != nil {
			return fmt.Errorf("failed to read from stdin: %w", err)
		}
		context = string(data)
	} else {
		context = c.Context
	}

	if context == "" {
		return fmt.Errorf("context cannot be empty")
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

	// Generate embedding
	embedder := c.Embedder
	if embedder == nil {
		embedder = embeddings.New("", "")
	}
	embedding, err := embedder.Generate(context)
	if err != nil {
		return fmt.Errorf("failed to generate embedding: %w", err)
	}

	// Generate unique ID
	idFunc := c.IDFunc
	if idFunc == nil {
		idFunc = func() string { return uuid.New().String() }
	}
	id := idFunc()

	// Store in database
	if err := database.Store(id, context, c.Reference, embedding, c.Tags); err != nil {
		return fmt.Errorf("failed to store context: %w", err)
	}

	// Output the ID
	fmt.Println(id)
	return nil
}
