package db

import (
	"os"
	"path/filepath"
	"testing"
)

func newTestDB(t *testing.T) *DB {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	d, err := NewWithPath(dbPath)
	if err != nil {
		t.Fatalf("failed to create test db: %v", err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

func TestNewWithPath(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "sub", "test.db")
	d, err := NewWithPath(dbPath)
	if err != nil {
		t.Fatalf("NewWithPath failed: %v", err)
	}
	defer d.Close()

	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Error("database file was not created")
	}
}

func TestNewWithPath_InvalidPath(t *testing.T) {
	_, err := NewWithPath("/dev/null/impossible/path/data.db")
	if err == nil {
		t.Error("expected error for invalid path")
	}
}

func TestStore(t *testing.T) {
	d := newTestDB(t)

	err := d.Store("id-1", "some context", "https://example.com", []float32{0.1, 0.2, 0.3}, []string{"tag1", "tag2"})
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}
}

func TestStoreDuplicateID(t *testing.T) {
	d := newTestDB(t)

	err := d.Store("dup-id", "ctx1", "ref1", []float32{0.1}, []string{})
	if err != nil {
		t.Fatalf("first Store failed: %v", err)
	}

	err = d.Store("dup-id", "ctx2", "ref2", []float32{0.2}, []string{})
	if err == nil {
		t.Error("expected error for duplicate ID")
	}
}

func TestGet(t *testing.T) {
	d := newTestDB(t)

	embedding := []float32{1.0, 2.0, 3.0}
	tags := []string{"alpha", "beta"}
	err := d.Store("get-1", "my context", "my-ref", embedding, tags)
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	entry, err := d.Get("get-1")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if entry.ID != "get-1" {
		t.Errorf("ID = %q, want %q", entry.ID, "get-1")
	}
	if entry.Context != "my context" {
		t.Errorf("Context = %q, want %q", entry.Context, "my context")
	}
	if entry.Reference != "my-ref" {
		t.Errorf("Reference = %q, want %q", entry.Reference, "my-ref")
	}
	if len(entry.Embedding) != 3 {
		t.Fatalf("Embedding length = %d, want 3", len(entry.Embedding))
	}
	for i, v := range embedding {
		if entry.Embedding[i] != v {
			t.Errorf("Embedding[%d] = %f, want %f", i, entry.Embedding[i], v)
		}
	}
	if len(entry.Tags) != 2 || entry.Tags[0] != "alpha" || entry.Tags[1] != "beta" {
		t.Errorf("Tags = %v, want [alpha beta]", entry.Tags)
	}
	if entry.CreatedAt.IsZero() {
		t.Error("CreatedAt should not be zero")
	}
}

func TestGetNotFound(t *testing.T) {
	d := newTestDB(t)

	_, err := d.Get("nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent ID")
	}
}

func TestAll(t *testing.T) {
	d := newTestDB(t)

	err := d.Store("a1", "first", "ref1", []float32{0.1}, []string{"t1"})
	if err != nil {
		t.Fatalf("Store 1 failed: %v", err)
	}
	err = d.Store("a2", "second", "ref2", []float32{0.2}, []string{"t2"})
	if err != nil {
		t.Fatalf("Store 2 failed: %v", err)
	}

	entries, err := d.All()
	if err != nil {
		t.Fatalf("All failed: %v", err)
	}

	if len(entries) != 2 {
		t.Fatalf("All returned %d entries, want 2", len(entries))
	}

	// All() orders by created_at DESC, so most recent first
	if entries[0].ID != "a2" {
		t.Errorf("first entry ID = %q, want %q", entries[0].ID, "a2")
	}
	if entries[1].ID != "a1" {
		t.Errorf("second entry ID = %q, want %q", entries[1].ID, "a1")
	}
}

func TestAllEmpty(t *testing.T) {
	d := newTestDB(t)

	entries, err := d.All()
	if err != nil {
		t.Fatalf("All failed: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("All returned %d entries, want 0", len(entries))
	}
}

func TestStoreEmptyTags(t *testing.T) {
	d := newTestDB(t)

	err := d.Store("et-1", "ctx", "ref", []float32{0.5}, []string{})
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	entry, err := d.Get("et-1")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if len(entry.Tags) != 0 {
		t.Errorf("Tags = %v, want empty slice", entry.Tags)
	}
}

func TestNew(t *testing.T) {
	d, err := New()
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	defer d.Close()

	// Should be able to store and retrieve
	err = d.Store("new-test", "ctx", "ref", []float32{0.1}, []string{})
	if err != nil {
		t.Fatalf("Store via New() failed: %v", err)
	}

	entry, err := d.Get("new-test")
	if err != nil {
		t.Fatalf("Get via New() failed: %v", err)
	}
	if entry.ID != "new-test" {
		t.Errorf("ID = %q, want %q", entry.ID, "new-test")
	}

	// Clean up the test entry
	d.conn.Exec("DELETE FROM entries WHERE id = ?", "new-test")
}

func TestClose(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	d, err := NewWithPath(dbPath)
	if err != nil {
		t.Fatalf("NewWithPath failed: %v", err)
	}

	if err := d.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	// Operations after close should fail
	err = d.Store("x", "ctx", "ref", []float32{0.1}, []string{})
	if err == nil {
		t.Error("expected error after Close")
	}
}
