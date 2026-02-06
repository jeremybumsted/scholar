package search

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/jeremybumsted/scholar/db"
)

// --- Cosine similarity tests ---

func TestCosineSimilarity_Identical(t *testing.T) {
	v := []float32{1.0, 2.0, 3.0}
	sim := cosineSimilarity(v, v)
	if math.Abs(float64(sim-1.0)) > 1e-6 {
		t.Errorf("similarity = %f, want 1.0", sim)
	}
}

func TestCosineSimilarity_Orthogonal(t *testing.T) {
	a := []float32{1.0, 0.0}
	b := []float32{0.0, 1.0}
	sim := cosineSimilarity(a, b)
	if math.Abs(float64(sim)) > 1e-6 {
		t.Errorf("similarity = %f, want 0.0", sim)
	}
}

func TestCosineSimilarity_DifferentLengths(t *testing.T) {
	a := []float32{1.0, 2.0}
	b := []float32{1.0, 2.0, 3.0}
	sim := cosineSimilarity(a, b)
	if sim != 0 {
		t.Errorf("similarity = %f, want 0.0", sim)
	}
}

func TestCosineSimilarity_ZeroVector(t *testing.T) {
	a := []float32{0.0, 0.0}
	b := []float32{1.0, 2.0}
	sim := cosineSimilarity(a, b)
	if sim != 0 {
		t.Errorf("similarity = %f, want 0.0", sim)
	}
}

func TestCosineSimilarity_KnownValue(t *testing.T) {
	a := []float32{1.0, 0.0}
	b := []float32{1.0, 1.0}
	// cos(45°) ≈ 0.7071
	sim := cosineSimilarity(a, b)
	expected := float32(1.0 / math.Sqrt(2.0))
	if math.Abs(float64(sim-expected)) > 1e-5 {
		t.Errorf("similarity = %f, want %f", sim, expected)
	}
}

func TestCosineSimilarity_EmptyVectors(t *testing.T) {
	sim := cosineSimilarity([]float32{}, []float32{})
	if sim != 0 {
		t.Errorf("similarity = %f, want 0.0", sim)
	}
}

func TestCosineSimilarity_NilVectors(t *testing.T) {
	sim := cosineSimilarity(nil, nil)
	if sim != 0 {
		t.Errorf("similarity = %f, want 0.0", sim)
	}
}

// --- Search command Run() tests ---

type mockEmbedder struct {
	embedding []float32
	err       error
}

func (m *mockEmbedder) Generate(text string) ([]float32, error) {
	return m.embedding, m.err
}

type mockLister struct {
	entries []db.Entry
	err     error
}

func (m *mockLister) All() ([]db.Entry, error) {
	return m.entries, m.err
}

func (m *mockLister) Close() error {
	return nil
}

func TestRun_EmptyQuery(t *testing.T) {
	cmd := &SearchCmd{Query: ""}
	err := cmd.Run()
	if err == nil {
		t.Error("expected error for empty query")
	}
}

func TestRun_EmbeddingError(t *testing.T) {
	cmd := &SearchCmd{
		Query:    "test",
		Limit:    5,
		Embedder: &mockEmbedder{err: fmt.Errorf("embedding failed")},
		DB:       &mockLister{},
	}
	err := cmd.Run()
	if err == nil {
		t.Error("expected error when embedding fails")
	}
}

func TestRun_DBError(t *testing.T) {
	cmd := &SearchCmd{
		Query:    "test",
		Limit:    5,
		Embedder: &mockEmbedder{embedding: []float32{1.0, 0.0}},
		DB:       &mockLister{err: fmt.Errorf("db failed")},
	}
	err := cmd.Run()
	if err == nil {
		t.Error("expected error when DB fails")
	}
}

func TestRun_Success(t *testing.T) {
	entries := []db.Entry{
		{ID: "e1", Context: "similar", Reference: "ref1", Embedding: []float32{1.0, 0.0}, Tags: []string{"a"}, CreatedAt: time.Now()},
		{ID: "e2", Context: "different", Reference: "ref2", Embedding: []float32{0.0, 1.0}, Tags: []string{"b"}, CreatedAt: time.Now()},
	}

	cmd := &SearchCmd{
		Query:    "test",
		Limit:    5,
		Embedder: &mockEmbedder{embedding: []float32{1.0, 0.0}},
		DB:       &mockLister{entries: entries},
	}
	err := cmd.Run()
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
}

func TestRun_LimitResults(t *testing.T) {
	entries := []db.Entry{
		{ID: "e1", Context: "a", Reference: "r1", Embedding: []float32{1.0, 0.0}, Tags: []string{}, CreatedAt: time.Now()},
		{ID: "e2", Context: "b", Reference: "r2", Embedding: []float32{0.9, 0.1}, Tags: []string{}, CreatedAt: time.Now()},
		{ID: "e3", Context: "c", Reference: "r3", Embedding: []float32{0.5, 0.5}, Tags: []string{}, CreatedAt: time.Now()},
	}

	cmd := &SearchCmd{
		Query:    "test",
		Limit:    2,
		Embedder: &mockEmbedder{embedding: []float32{1.0, 0.0}},
		DB:       &mockLister{entries: entries},
	}
	err := cmd.Run()
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
}

func TestRun_DefaultLimit(t *testing.T) {
	cmd := &SearchCmd{
		Query:    "test",
		Limit:    0, // should default to 9
		Embedder: &mockEmbedder{embedding: []float32{1.0}},
		DB:       &mockLister{entries: []db.Entry{}},
	}
	err := cmd.Run()
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
}

func TestRun_EmptyDB(t *testing.T) {
	cmd := &SearchCmd{
		Query:    "test",
		Limit:    5,
		Embedder: &mockEmbedder{embedding: []float32{1.0}},
		DB:       &mockLister{entries: []db.Entry{}},
	}
	err := cmd.Run()
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
}
