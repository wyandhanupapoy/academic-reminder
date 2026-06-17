package models

import "gorm.io/gorm"

type Group struct {
	gorm.Model
	Name   string `json:"name" gorm:"uniqueIndex;not null"`
	ChatID string `json:"chat_id" gorm:"not null"` // Telegram Chat ID
}
