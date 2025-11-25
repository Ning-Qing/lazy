package model

import "gorm.io/gorm"

type Goods struct {
	Name     string `json:"name"`
	Location string `json:"location"`

	gorm.Model
}

func (g *Goods) Create() error {
	if err := db.Create(g).Error; err != nil {
		return err
	}
	return nil
}
