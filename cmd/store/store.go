package store

import (
	"fmt"
	"io"
	"os"

	"github.com/google/uuid"
	"github.com/jeremybumsted/scholar/db"
	"github.com/jeremybumsted/scholar/embeddings"
)

type StoreCmd struct {
	Context   string   `help:"Context to store (reads from stdin if not provided)"`
	Reference string   `short:"r" help:"Optional reference URL or identifier"`
	Tags      []string `short:"t" help:"Optional tags to associate with the context"`
}

func (c *StoreCmd) Run() error {
	// Read context from stdin if not provided
	var context string
	if c.Context == "" {
		data, err := io.ReadAll(os.Stdin)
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
	database, err := db.New()
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer database.Close()

	// Generate embedding using Ollama
	embeddingClient := embeddings.New("", "")
	embedding, err := embeddingClient.Generate(context)
	if err != nil {
		return fmt.Errorf("failed to generate embedding: %w", err)
	}

	// Generate unique ID
	id := uuid.New().String()

	// Store in database
	if err := database.Store(id, context, c.Reference, embedding, c.Tags); err != nil {
		return fmt.Errorf("failed to store context: %w", err)
	}

	// Output the ID
	fmt.Println(id)
	return nil
}
