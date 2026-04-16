package models

import "time"

type Favorite struct {
	ID        uint `gorm:"primaryKey"`
	UserID    uint `json:"user_id"`
	BookID    uint `json:"book_id"`
	CreatedAt time.Time
}
