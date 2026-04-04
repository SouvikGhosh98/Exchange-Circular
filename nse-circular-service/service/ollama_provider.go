package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"nse-circular-service/config"
)

type ollamaEmbeddingProvider struct {
	baseURL string
	model   string
}

func NewOllamaEmbeddingProvider() EmbeddingProvider {
	appConf := config.Application()
	baseURL := appConf.Ollama.BaseURL
	if baseURL == "" {
		baseURL = "http://localhost:11434" // Default fallback
	}
	
	return &ollamaEmbeddingProvider{
		baseURL: baseURL,
		model:   appConf.Ollama.EmbeddingModel,
	}
}

type ollamaEmbedRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

type ollamaEmbedResponse struct {
	Embedding []float32 `json:"embedding"`
}

func (p *ollamaEmbeddingProvider) GenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	embeddings := make([][]float32, len(texts))

	for i, text := range texts {
		payload, err := json.Marshal(ollamaEmbedRequest{
			Model:  p.model,
			Prompt: text,
		})
		if err != nil {
			return nil, err
		}

		req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s/api/embeddings", p.baseURL), bytes.NewBuffer(payload))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("ollama api error (status %d): %s", resp.StatusCode, string(body))
		}

		var result ollamaEmbedResponse
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return nil, err
		}
		embeddings[i] = result.Embedding
	}

	return embeddings, nil
}
