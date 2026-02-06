package embeddings

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const (
	defaultOllamaURL = "http://localhost:11434"
	defaultModel     = "embeddinggemma"
)

type OllamaClient struct {
	url    string
	model  string
	client *http.Client
}

// EmbedRequest is the request payload for Ollama embedding API
type embedRequest struct {
	Model string `json:"model"`
	Input string `json:"input"`
}

// EmbedResponse is the response from Ollama embedding API
type embedResponse struct {
	Embeddings [][]float32 `json:"embeddings"`
	Error      string      `json:"error"`
}

func New(url, model string) *OllamaClient {
	if url == "" {
		url = defaultOllamaURL
	}
	if model == "" {
		model = defaultModel
	}

	return &OllamaClient{
		url:    url,
		model:  model,
		client: &http.Client{},
	}
}

// Generate creates an embedding for the given text
func (o *OllamaClient) Generate(text string) ([]float32, error) {
	if text == "" {
		return nil, fmt.Errorf("text cannot be empty")
	}

	reqBody := embedRequest{
		Model: o.model,
		Input: text,
	}

	reqJSON, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := o.client.Post(
		fmt.Sprintf("%s/api/embed", o.url),
		"application/json",
		bytes.NewReader(reqJSON),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to call Ollama API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Ollama API returned %d: %s", resp.StatusCode, string(body))
	}

	var respBody embedResponse
	if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if respBody.Error != "" {
		return nil, fmt.Errorf("Ollama error: %s", respBody.Error)
	}

	if len(respBody.Embeddings) == 0 {
		return nil, fmt.Errorf("no embeddings returned")
	}

	return respBody.Embeddings[0], nil
}
