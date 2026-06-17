package models

import "gorm.io/gorm"

type Subject struct {
	gorm.Model
	Name string `json:"name" gorm:"uniqueIndex;not null"`
	Code string `json:"code"`
}
