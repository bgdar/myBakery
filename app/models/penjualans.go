package models

import (
	"github.com/goravel/framework/database/orm"
)

type Penjualans struct {
	orm.Model
	NamePenjualan string  `json:"name_penjualan" db:"name_penjualan"`
	Description   *string `json:"description" db:"description"`
	PathImg       *string `json:"path_img" db:"path_img"`
	AdminId       any     `json:"admin_id" db:"admin_id"`
}

func (r *Penjualans) TableName() string {
	return "penjualans"
}
