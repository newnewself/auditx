package model

import "time"

type Task struct {
	ID          uint      `gorm:"primaryKey"`
	UserID      uint      `gorm:"not null"`
	Content     string    `gorm:"not null;size:1000"`
	ContentType string    `gorm:"not null;size:32"`
	ReviewerID  string    `gorm:"size:64"`
	Status      string    `gorm:"not null;size:32"`
	Result      string    `gorm:"size:1000"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime"`
}
