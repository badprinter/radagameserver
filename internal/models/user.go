package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model `json:"-"`
	ID         uint       `gorm:"primarykey"`
	Name       string     `json:"name"`
	Birthday   *time.Time `json:"birthday"`
}

func (u User) GetId() uint { return u.ID }
