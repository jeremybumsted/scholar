package embeddings

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNew_Defaults(t *testing.T) {
	c := New("", "")
	if c.url != defaultOllamaURL {
		t.Errorf("url = %q, want %q", c.url, defaultOllamaURL)
	}
	if c.model != defaultModel {
		t.Errorf("model = %q, want %q", c.model, defaultModel)
	}
}

func TestNew_Custom(t *testing.T) {
	c := New("http://custom:1234", "mymodel")
	if c.url != "http://custom:1234" {
		t.Errorf("url = %q, want %q", c.url, "http://custom:1234")
	}
	if c.model != "mymodel" {
		t.Errorf("model = %q, want %q", c.model, "mymodel")
	}
}

func TestGenerate_Success(t *testing.T) {
	expected := []float32{0.1, 0.2, 0.3}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/embed" {
			t.Errorf("path = %q, want /api/embed", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want POST", r.Method)
		}

		var req embedRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}
		if req.Input != "hello world" {
			t.Errorf("input = %q, want %q", req.Input, "hello world")
		}
		if req.Model != defaultModel {
			t.Errorf("model = %q, want %q", req.Model, defaultModel)
		}

		resp := embedResponse{Embeddings: [][]float32{expected}}
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	c := New(srv.URL, "")
	result, err := c.Generate("hello world")
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if len(result) != len(expected) {
		t.Fatalf("result length = %d, want %d", len(result), len(expected))
	}
	for i, v := range expected {
		if result[i] != v {
			t.Errorf("result[%d] = %f, want %f", i, result[i], v)
		}
	}
}

func TestGenerate_EmptyText(t *testing.T) {
	c := New("http://localhost:9999", "")
	_, err := c.Generate("")
	if err == nil {
		t.Error("expected error for empty text")
	}
}

func TestGenerate_APIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("internal server error"))
	}))
	defer srv.Close()

	c := New(srv.URL, "")
	_, err := c.Generate("test")
	if err == nil {
		t.Error("expected error for 500 response")
	}
}

func TestGenerate_OllamaError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := embedResponse{Error: "model not found"}
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	c := New(srv.URL, "")
	_, err := c.Generate("test")
	if err == nil {
		t.Error("expected error for Ollama error response")
	}
}

func TestGenerate_NoEmbeddings(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := embedResponse{Embeddings: [][]float32{}}
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	c := New(srv.URL, "")
	_, err := c.Generate("test")
	if err == nil {
		t.Error("expected error for empty embeddings")
	}
}

func TestGenerate_ConnectionError(t *testing.T) {
	c := New("http://localhost:1", "") // port 1 should be unreachable
	_, err := c.Generate("test")
	if err == nil {
		t.Error("expected error for unreachable server")
	}
}

func TestGenerate_InvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	}))
	defer srv.Close()

	c := New(srv.URL, "")
	_, err := c.Generate("test")
	if err == nil {
		t.Error("expected error for invalid JSON response")
	}
}
