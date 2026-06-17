package models

import (
	"time"
	"gorm.io/gorm"
)

type Task struct {
	gorm.Model
	Title       string    `json:"title" gorm:"not null"`
	Description string    `json:"description"`
	Deadline    time.Time `json:"deadline" gorm:"not null"`
	
	// Foreign Keys
	GroupID   uint      `json:"group_id"`
	Group     Group     `json:"group" gorm:"foreignKey:GroupID"`
	SubjectID uint      `json:"subject_id"`
	Subject   Subject   `json:"subject" gorm:"foreignKey:SubjectID"`

	// Notification State
	ReminderLevel int    `json:"reminder_level" gorm:"default:0"` // 0: None, 1: H-7, 2: H-3, 3: H-1, 4: H-1Hour
	IsCompleted   bool   `json:"is_completed" gorm:"default:false"`
	Recurrence    string `json:"recurrence" gorm:"default:'none'"` // none, daily, weekly, monthly
}