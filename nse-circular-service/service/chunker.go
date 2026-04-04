package service

import (
	"strings"
)

// ChunkText splits a large string into smaller overlapping chunks for embedding
func ChunkText(text string, chunkSize int, overlap int) []string {
	if text == "" {
		return nil
	}
	
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}

	var chunks []string
	for i := 0; i < len(words); i += (chunkSize - overlap) {
		end := i + chunkSize
		if end > len(words) {
			end = len(words)
		}
		
		chunk := strings.Join(words[i:end], " ")
		chunks = append(chunks, chunk)
		
		if end == len(words) {
			break
		}
	}

	return chunks
}
