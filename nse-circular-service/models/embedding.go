package models

import (
	"time"
	"github.com/pgvector/pgvector-go"
)

// Embedding represents a single vector embedding for a circular chunk or text
type Embedding struct {
	ID         uint            `gorm:"primaryKey" json:"id"`
	CircularID uint            `gorm:"index;not null" json:"circular_id"`
	Embedding  pgvector.Vector `gorm:"type:vector(768)" json:"embedding"`
	Content    string          `json:"content"`
	Metadata   string          `json:"metadata"` // For simplicity, storing as string (or jsonb)
	CreatedAt  time.Time       `json:"created_at"`
}

func (Embedding) TableName() string {
	return "circular_embeddings"
}
