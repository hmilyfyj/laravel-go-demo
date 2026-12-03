package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTasksTable(ctx context.Context) error {
	return schema.Create(ctx, "tasks", func(table *schema.Blueprint) {
		table.ID()
		table.String("title").Length(120)
		table.Text("notes").Nullable()
		table.String("priority").Length(16).Default("medium")
		table.Boolean("completed").Default(false)
		table.Timestamp("completed_at").Nullable()
		table.Timestamps()

		table.Index("completed", "created_at")
	})
}
