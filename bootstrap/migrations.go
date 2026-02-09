package bootstrap

import (
	"github.com/goravel/framework/contracts/database/schema"

	"github.com/bgdar/myBakery/database/migrations"
)

func Migrations() []schema.Migration {
	return []schema.Migration{
		// atur urutannya agar relasi yang di butuhkan ada duluan
		&migrations.M20260206151942AdminTable{},
		&migrations.M20260207022329UserTable{},
		&migrations.M20210101000001CreateJobsTable{},
		&migrations.M20260204172802ProductTable{},
		&migrations.M20260204172812PenjualanTable{},
	}
}
