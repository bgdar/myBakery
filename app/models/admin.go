package models

import (
	"github.com/goravel/framework/database/orm"
	// "github.com/goravel/framework/support/carbon"
)

type Admin struct {
	orm.Model          // otomatis id , CreateAt , UpdateAt
	Name       string  `json:"name" db:"name" form:"name"`
	Email      *string `json:"email" db:"email" form:"email"`
	Password   string  `json:"password" db:"password" form:"password"`
	CodeRendem *string `json:"code_rendem" db:"code_rendem" form:"code_rendem"`
	// CreatedAt  carbon.DateTime `json:"created_at" db:"created_at"`
	// UpdateAt   carbon.DateTime `json:"update_at" db:"update_at"`
	orm.SoftDeletes
}

func (r *Admin) TableName() string {
	return "admins"
}
