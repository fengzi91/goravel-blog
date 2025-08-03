package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"
	"github.com/goravel/framework/facades"
)

type M20240101000004CreateTagsTable struct{}

// Signature The unique signature for the migration.
func (r *M20240101000004CreateTagsTable) Signature() string {
	return "20240101000004_create_tags_table"
}

// Up Run the migrations.
func (r *M20240101000004CreateTagsTable) Up() error {
	return facades.Schema().Create("tags", func(table schema.Blueprint) {
		table.ID("id")
		table.String("name")
		table.String("slug")
		table.TimestampsTz()

		table.Index("slug")
	})
}

// Down Reverse the migrations.
func (r *M20240101000004CreateTagsTable) Down() error {
	return facades.Schema().DropIfExists("tags")
}
