package models

import (
	"encoding/json"
	"time"
)

// StructuredCircularData stores extraction results from an LLM for a specific circular
type StructuredCircularData struct {
	ID         uint            `gorm:"primaryKey" json:"id"`
	CircularID uint            `gorm:"index;not null" json:"circular_id"`
	DataType   string          `gorm:"index" json:"data_type"` // e.g., "ISIN_CHANGE"
	Data       json.RawMessage `gorm:"type:jsonb" json:"data"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`

	// Relationship to Circular
	Circular Circular `gorm:"foreignKey:CircularID" json:"circular,omitempty"`
}

func (StructuredCircularData) TableName() string {
	return "structured_circular_data"
}
