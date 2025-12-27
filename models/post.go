package models

import "gorm.io/gorm"

type Post struct {
	gorm.Model
	Title   string `json:"title"`
	Slug    string `json:"slug" gorm:"unique"`
	Content string `json:"content"`

	UserID uint `json:"user_id" gorm:"constraint:OnDelete:CASCADE;"`
	User   User `json:"user"`
}
