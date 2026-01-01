package models

import "gorm.io/gorm"

type Impression struct {
	gorm.Model
	PostId uint `json:"post_id" gorm:"constraint:OnDelete:CASCADE;"`
	Post   Post `json:"post"`
}
