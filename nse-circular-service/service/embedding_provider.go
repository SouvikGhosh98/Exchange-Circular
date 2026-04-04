package service

import (
	"context"
)

// EmbeddingProvider is an interface that can be implemented for different AI providers (OpenAI, Gemini, etc.)
type EmbeddingProvider interface {
	GenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error)
}
