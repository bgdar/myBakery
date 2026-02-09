package migrations

import (
	"github.com/bgdar/myBakery/app/facades"
	"github.com/goravel/framework/contracts/database/schema"
)

type M20260204172812PenjualanTable struct{}

// Signature The unique signature for the migration.
func (r *M20260204172812PenjualanTable) Signature() string {
	return "20260204172812_penjualan_table"
}

// Up Run the migrations.
func (r *M20260204172812PenjualanTable) Up() error {
	if !facades.Schema().HasTable("penjualans") {
		return facades.Schema().Create("penjualans", func(table schema.Blueprint) {
			table.ID().AutoIncrement()
			table.String("name_penjualan")
			table.String("description").Nullable()
			table.String("path_img").Nullable()
			table.UnsignedBigInteger("admin_id")
			table.Foreign("admin_id").References("id").On("admins").CascadeOnDelete().CascadeOnDelete().CascadeOnUpdate()
			table.Timestamp("created_at").UseCurrent()
			table.Timestamp("update_at").UseCurrent()
		})

	}
	return nil
}

// Down Reverse the migrations.
func (r *M20260204172812PenjualanTable) Down() error {
	return facades.Schema().DropIfExists("penjualans")
}
