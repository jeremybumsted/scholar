package store

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeremybumsted/scholar/db"
)

type mockEmbedder struct {
	embedding []float32
	err       error
}

func (m *mockEmbedder) Generate(text string) ([]float32, error) {
	return m.embedding, m.err
}

type mockStore struct {
	stored    bool
	storeErr  error
}

func (m *mockStore) Store(id, context, reference string, embedding []float32, tags []string) error {
	m.stored = true
	return m.storeErr
}

func (m *mockStore) Close() error {
	return nil
}

func TestRun_WithContext(t *testing.T) {
	ms := &mockStore{}
	cmd := &StoreCmd{
		Context:   "test context",
		Reference: "https://example.com",
		Tags:      []string{"tag1"},
		DB:        ms,
		Embedder:  &mockEmbedder{embedding: []float32{0.1, 0.2}},
		IDFunc:    func() string { return "fixed-id" },
	}

	err := cmd.Run()
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if !ms.stored {
		t.Error("expected Store to be called")
	}
}

func TestRun_FromStdin(t *testing.T) {
	ms := &mockStore{}
	cmd := &StoreCmd{
		Context:   "",
		Reference: "ref",
		DB:        ms,
		Embedder:  &mockEmbedder{embedding: []float32{0.1}},
		IDFunc:    func() string { return "stdin-id" },
		Stdin:     strings.NewReader("stdin context"),
	}

	err := cmd.Run()
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if !ms.stored {
		t.Error("expected Store to be called")
	}
}

func TestRun_EmptyContext(t *testing.T) {
	cmd := &StoreCmd{
		Context: "",
		DB:      &mockStore{},
		Embedder: &mockEmbedder{embedding: []float32{0.1}},
		Stdin:   bytes.NewReader([]byte("")),
	}

	err := cmd.Run()
	if err == nil {
		t.Error("expected error for empty context")
	}
}

func TestRun_EmbeddingError(t *testing.T) {
	cmd := &StoreCmd{
		Context:  "test",
		DB:       &mockStore{},
		Embedder: &mockEmbedder{err: fmt.Errorf("embedding failed")},
	}

	err := cmd.Run()
	if err == nil {
		t.Error("expected error when embedding fails")
	}
}

func TestRun_StoreError(t *testing.T) {
	cmd := &StoreCmd{
		Context:  "test",
		DB:       &mockStore{storeErr: fmt.Errorf("db error")},
		Embedder: &mockEmbedder{embedding: []float32{0.1}},
		IDFunc:   func() string { return "id" },
	}

	err := cmd.Run()
	if err == nil {
		t.Error("expected error when store fails")
	}
}

type errReader struct{}

func (e *errReader) Read(p []byte) (int, error) {
	return 0, fmt.Errorf("stdin read error")
}

func TestRun_StdinReadError(t *testing.T) {
	cmd := &StoreCmd{
		Context: "",
		DB:      &mockStore{},
		Embedder: &mockEmbedder{embedding: []float32{0.1}},
		Stdin:   &errReader{},
	}

	err := cmd.Run()
	if err == nil {
		t.Error("expected error for stdin read failure")
	}
}

func TestRun_NoTags(t *testing.T) {
	ms := &mockStore{}
	cmd := &StoreCmd{
		Context:  "test",
		DB:       ms,
		Embedder: &mockEmbedder{embedding: []float32{0.1}},
		IDFunc:   func() string { return "id" },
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

	cmd := &StoreCmd{
		Context:   "integration test context",
		Reference: "https://example.com",
		Tags:      []string{"integration"},
		DB:        database,
		Embedder:  &mockEmbedder{embedding: []float32{0.5, 0.6}},
		IDFunc:    func() string { return "int-store-id" },
	}

	err = cmd.Run()
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	// Verify it was actually stored
	entry, err := database.Get("int-store-id")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if entry.Context != "integration test context" {
		t.Errorf("Context = %q, want %q", entry.Context, "integration test context")
	}
}
