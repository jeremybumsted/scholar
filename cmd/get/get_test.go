package get

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/jeremybumsted/scholar/db"
)

type mockReader struct {
	entry *db.Entry
	err   error
}

func (m *mockReader) Get(id string) (*db.Entry, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.entry, nil
}

func (m *mockReader) Close() error {
	return nil
}

func TestRun_EmptyID(t *testing.T) {
	cmd := &GetCmd{ID: ""}
	err := cmd.Run()
	if err == nil {
		t.Error("expected error for empty ID")
	}
}

func TestRun_Success(t *testing.T) {
	entry := &db.Entry{
		ID:        "test-id",
		Context:   "test context",
		Reference: "https://example.com",
		Embedding: []float32{0.1, 0.2},
		Tags:      []string{"tag1"},
		CreatedAt: time.Now(),
	}

	cmd := &GetCmd{
		ID: "test-id",
		DB: &mockReader{entry: entry},
	}

	err := cmd.Run()
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
}

func TestRun_NotFound(t *testing.T) {
	cmd := &GetCmd{
		ID: "missing",
		DB: &mockReader{err: fmt.Errorf("entry not found")},
	}

	err := cmd.Run()
	if err == nil {
		t.Error("expected error for not found")
	}
}

func TestRun_DBError(t *testing.T) {
	cmd := &GetCmd{
		ID: "id",
		DB: &mockReader{err: fmt.Errorf("database connection failed")},
	}

	err := cmd.Run()
	if err == nil {
		t.Error("expected error for DB failure")
	}
}

func TestRun_EmptyTags(t *testing.T) {
	entry := &db.Entry{
		ID:        "test-id",
		Context:   "ctx",
		Reference: "ref",
		Embedding: []float32{0.1},
		Tags:      []string{},
		CreatedAt: time.Now(),
	}

	cmd := &GetCmd{
		ID: "test-id",
		DB: &mockReader{entry: entry},
	}

	err := cmd.Run()
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
}

func TestRun_NilTags(t *testing.T) {
	entry := &db.Entry{
		ID:        "test-id",
		Context:   "ctx",
		Reference: "ref",
		Embedding: []float32{0.1},
		Tags:      nil,
		CreatedAt: time.Now(),
	}

	cmd := &GetCmd{
		ID: "test-id",
		DB: &mockReader{entry: entry},
	}

	err := cmd.Run()
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
}

func TestRun_Integration(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	database, err := db.NewWithPath(dbPath)
	if err != nil {
		t.Fatalf("failed to create test db: %v", err)
	}
	defer database.Close()

	err = database.Store("int-id", "integration context", "ref", []float32{0.1}, []string{"tag"})
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	cmd := &GetCmd{
		ID: "int-id",
		DB: database,
	}
	err = cmd.Run()
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
}

func TestRun_IntegrationNotFound(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	database, err := db.NewWithPath(dbPath)
	if err != nil {
		t.Fatalf("failed to create test db: %v", err)
	}
	defer database.Close()

	cmd := &GetCmd{
		ID: "nonexistent",
		DB: database,
	}
	err = cmd.Run()
	if err == nil {
		t.Error("expected error for nonexistent ID")
	}
}
