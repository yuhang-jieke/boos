package model

import "gorm.io/gorm"

type Tou struct {
	gorm.Model
	Title   string `gorm:"type:varchar(30);comment:标题"`
	Content string `gorm:"type:varchar(30);comment:内容"`
	TypeId  int    `gorm:"type:int(11);comment:类型Id"`
}

func (t *Tou) TousAdd(db *gorm.DB) error {
	return db.Create(&t).Error
}

type Types struct {
	gorm.Model
	Name    string `gorm:"type:varchar(30);comment:类型名称"`
	Title   string `gorm:"type:varchar(30);comment:标题"`
	Content string `gorm:"type:varchar(30);comment:内容"`
}
