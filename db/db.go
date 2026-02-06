package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Entry struct {
	ID        string    `json:"id"`
	Context   string    `json:"context"`
	Reference string    `json:"reference"`
	Embedding []float32 `json:"embedding"`
	Tags      []string  `json:"tags"`
	CreatedAt time.Time `json:"created_at"`
}

type DB struct {
	conn *sql.DB
}

func New() (*DB, error) {
	// Ensure ~/.scholar directory exists
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	scholarDir := filepath.Join(homeDir, ".scholar")
	if err := os.MkdirAll(scholarDir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create scholar directory: %w", err)
	}

	// Open database
	dbPath := filepath.Join(scholarDir, "data.db")
	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db := &DB{conn: conn}

	// Initialize schema
	if err := db.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return db, nil
}

func (d *DB) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS entries (
		id TEXT PRIMARY KEY,
		context TEXT NOT NULL,
		reference TEXT NOT NULL,
		embedding TEXT NOT NULL,
		tags TEXT NOT NULL,
		created_at TIMESTAMP NOT NULL
	);
	
	CREATE INDEX IF NOT EXISTS idx_created_at ON entries(created_at);
	`

	_, err := d.conn.Exec(schema)
	return err
}

func (d *DB) Store(id string, context string, reference string, embedding []float32, tags []string) error {
	embeddingJSON, err := json.Marshal(embedding)
	if err != nil {
		return fmt.Errorf("failed to marshal embedding: %w", err)
	}

	tagsJSON, err := json.Marshal(tags)
	if err != nil {
		return fmt.Errorf("failed to marshal tags: %w", err)
	}

	query := `
	INSERT INTO entries (id, context, reference, embedding, tags, created_at)
	VALUES (?, ?, ?, ?, ?, ?)
	`

	_, err = d.conn.Exec(query, id, context, reference, string(embeddingJSON), string(tagsJSON), time.Now())
	if err != nil {
		return fmt.Errorf("failed to store entry: %w", err)
	}

	return nil
}

func (d *DB) Get(id string) (*Entry, error) {
	query := `
	SELECT id, context, reference, embedding, tags, created_at
	FROM entries
	WHERE id = ?
	`

	row := d.conn.QueryRow(query, id)

	var entry Entry
	var embeddingJSON string
	var tagsJSON string

	err := row.Scan(&entry.ID, &entry.Context, &entry.Reference, &embeddingJSON, &tagsJSON, &entry.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("entry not found")
		}
		return nil, fmt.Errorf("failed to get entry: %w", err)
	}

	if err := json.Unmarshal([]byte(embeddingJSON), &entry.Embedding); err != nil {
		return nil, fmt.Errorf("failed to unmarshal embedding: %w", err)
	}

	if err := json.Unmarshal([]byte(tagsJSON), &entry.Tags); err != nil {
		return nil, fmt.Errorf("failed to unmarshal tags: %w", err)
	}

	return &entry, nil
}

func (d *DB) All() ([]Entry, error) {
	query := `
	SELECT id, context, reference, embedding, tags, created_at
	FROM entries
	ORDER BY created_at DESC
	`

	rows, err := d.conn.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query entries: %w", err)
	}
	defer rows.Close()

	var entries []Entry
	for rows.Next() {
		var entry Entry
		var embeddingJSON string
		var tagsJSON string

		err := rows.Scan(&entry.ID, &entry.Context, &entry.Reference, &embeddingJSON, &tagsJSON, &entry.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan entry: %w", err)
		}

		if err := json.Unmarshal([]byte(embeddingJSON), &entry.Embedding); err != nil {
			return nil, fmt.Errorf("failed to unmarshal embedding: %w", err)
		}

		if err := json.Unmarshal([]byte(tagsJSON), &entry.Tags); err != nil {
			return nil, fmt.Errorf("failed to unmarshal tags: %w", err)
		}

		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate entries: %w", err)
	}

	return entries, nil
}

func (d *DB) Close() error {
	return d.conn.Close()
}
