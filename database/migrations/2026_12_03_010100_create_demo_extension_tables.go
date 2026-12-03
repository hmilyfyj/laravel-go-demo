package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDemoExtensionTables(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("is_admin").Default(false)
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "task_comments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("task_id").Constrained().CascadeOnDelete()
		table.String("author").Length(60).Default("匿名访客")
		table.String("body").Length(300)
		table.Timestamps()

		table.Index("task_id", "created_at")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "activity_logs", func(table *schema.Blueprint) {
		table.ID()
		table.String("category").Length(32)
		table.String("title").Length(160)
		table.Text("detail").Nullable()
		table.Timestamps()

		table.Index("category", "created_at")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "uploaded_files", func(table *schema.Blueprint) {
		table.ID()
		table.String("original_name").Length(200)
		table.String("stored_path").Length(255)
		table.String("disk").Length(32).Default("local")
		table.String("mime_type").Length(120)
		table.BigInteger("size_bytes")
		table.String("uploaded_by").Length(80).Default("匿名访客")
		table.Timestamps()
	})
}
