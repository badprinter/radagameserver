package models

import (
	"gorm.io/gorm"
)

type Game struct {
	gorm.Model
	Title    string
	AuthorID uint
}

func (g Game) GetId() uint {
	return g.ID
}
