package model

import "gorm.io/gorm"

type Friend struct {
	gorm.Model
	Name string `gorm:"type:varchar(30);comment:姓名"`
}

func (f *Friend) Create(db *gorm.DB) error {
	return db.Create(&f).Error
}
