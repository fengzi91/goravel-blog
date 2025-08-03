package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"
	"github.com/goravel/framework/facades"
)

type M20240101000005CreatePostTagsTable struct{}

// Signature The unique signature for the migration.
func (r *M20240101000005CreatePostTagsTable) Signature() string {
	return "20240101000005_create_post_tags_table"
}

// Up Run the migrations.
func (r *M20240101000005CreatePostTagsTable) Up() error {
	return facades.Schema().Create("post_tags", func(table schema.Blueprint) {
		table.ID("id")
		table.BigInteger("post_id")
		table.BigInteger("tag_id")
		table.TimestampsTz()

		table.Index("post_id")
		table.Index("tag_id")
		table.Unique("post_id", "tag_id")
	})
}

// Down Reverse the migrations.
func (r *M20240101000005CreatePostTagsTable) Down() error {
	return facades.Schema().DropIfExists("post_tags")
}
