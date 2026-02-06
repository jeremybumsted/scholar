package get

import (
	"encoding/json"
	"fmt"

	"github.com/jeremybumsted/scholar/db"
)

type DataReader interface {
	Get(id string) (*db.Entry, error)
	Close() error
}

type GetCmd struct {
	ID string `arg:"" help:"ID of the context entry to get"`

	// Dependencies (injected for testing, defaults used in production)
	DB DataReader `kong:"-"`
}

func (c *GetCmd) Run() error {
	if c.ID == "" {
		return fmt.Errorf("ID is required")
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

	// Retrieve entry
	entry, err := database.Get(c.ID)
	if err != nil {
		return err
	}

	// Output as JSON (without embedding for brevity)
	output := map[string]interface{}{
		"id":         entry.ID,
		"context":    entry.Context,
		"reference":  entry.Reference,
		"tags":       entry.Tags,
		"created_at": entry.CreatedAt,
	}

	jsonBytes, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal output: %w", err)
	}

	fmt.Println(string(jsonBytes))
	return nil
}
