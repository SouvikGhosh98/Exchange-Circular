package models

type ApplicationConfig struct {
	Name         string `json:"name" yaml:"name"`
	Port         int    `json:"port" yaml:"port"`
	BufferLength int    `json:"buffer_length" yaml:"buffer_length"`
	ChunkSize    int    `json:"chunk_size" yaml:"chunk_size"`
	ChunkOverlap int    `json:"chunk_overlap" yaml:"chunk_overlap"`
	Ollama       Ollama `json:"ollama" yaml:"ollama"`
}

type Ollama struct {
	BaseURL        string `json:"base_url" yaml:"base_url"`
	EmbeddingModel string `json:"embedding_model" yaml:"embedding_model"`
	GenerationModel string `json:"generation_model" yaml:"generation_model"`
}
