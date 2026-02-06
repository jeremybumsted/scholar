package get

import (
	"encoding/json"
	"fmt"

	"github.com/jeremybumsted/scholar/db"
)

type GetCmd struct {
	ID string `arg:"" help:"ID of the context entry to get"`
}

func (c *GetCmd) Run() error {
	if c.ID == "" {
		return fmt.Errorf("ID is required")
	}

	// Initialize database
	database, err := db.New()
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer database.Close()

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
