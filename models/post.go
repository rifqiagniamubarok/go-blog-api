package models

import "gorm.io/gorm"

type Post struct {
	gorm.Model
	Title   string `json:"title" gorm:"not null"`
	Slug    string `json:"slug" gorm:"unique;not null"`
	Content string `json:"content" gorm:"not null"`

	UserID uint `json:"user_id" gorm:"not null;constraint:OnDelete:CASCADE;"`
	User   User `json:"user"`

	ImpressionCount int `json:"impression_count" gorm:"-"`
}
