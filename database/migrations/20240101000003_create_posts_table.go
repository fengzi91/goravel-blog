package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"
	"github.com/goravel/framework/facades"
)

type M20240101000003CreatePostsTable struct{}

// Signature The unique signature for the migration.
func (r *M20240101000003CreatePostsTable) Signature() string {
	return "20240101000003_create_posts_table"
}

// Up Run the migrations.
func (r *M20240101000003CreatePostsTable) Up() error {
	return facades.Schema().Create("posts", func(table schema.Blueprint) {
		table.ID("id")
		table.String("title")
		table.Text("content")
		table.String("excerpt", 500)
		table.String("slug")
		table.String("status").Default("draft")
		table.Timestamp("published_at").Nullable()
		table.BigInteger("user_id")
		table.TimestampsTz()

		table.Index("user_id")
		table.Index("status")
		table.Index("published_at")
	})
}

// Down Reverse the migrations.
func (r *M20240101000003CreatePostsTable) Down() error {
	return facades.Schema().DropIfExists("posts")
}
