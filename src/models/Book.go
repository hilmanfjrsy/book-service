package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Book struct {
	ID         uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
	Title      string    `gorm:"size:255;not null" json:"title"`
	Author     string    `gorm:"size:255;not null" json:"author"`
	Publisher  string    `gorm:"size:255;not null" json:"publisher"`
	Year       int       `gorm:"not null" json:"year"`
	CategoryID uuid.UUID `gorm:"type:uuid;not null" json:"category_id"`
	CreatedAt  time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt  time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

func (b *Book) BeforeCreate(tx *gorm.DB) error {
	b.ID = uuid.New()
	return nil
}
