package models

import "time"

// IsinChange represents structured data about an ISIN change
type IsinChange struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	CircularID    uint      `gorm:"index;not null" json:"circular_id"`
	CompanyName   string    `gorm:"type:text;not null" json:"company_name"`
	NewIsin       string    `gorm:"type:text;not null" json:"new_isin"`
	EffectiveDate time.Time `gorm:"type:date" json:"effective_date"`
	CreatedAt     time.Time `json:"created_at"`

	// Relationship to Circular
	Circular Circular `gorm:"foreignKey:CircularID" json:"circular,omitempty"`
}

func (IsinChange) TableName() string {
	return "isin_changes"
}
