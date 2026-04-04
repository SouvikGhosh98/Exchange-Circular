package models

import "time"

// Circular represents a single entry from the NSE RSS feed
type Circular struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Title       string    `gorm:"not null" json:"title"`
	Link        string    `gorm:"uniqueIndex;not null" json:"link"`
	Description string    `json:"description"`
	Content     string    `json:"content"`
	PubDate     time.Time `json:"pub_date"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Circular) TableName() string {
	return "circulars"
}
