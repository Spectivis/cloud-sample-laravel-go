package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEntriesTable(ctx context.Context) error {
	return schema.Create(ctx, "entries", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(80)
		table.String("message").Length(500)
		table.String("photo_path").Nullable()
		table.Timestamp("processed_at").Nullable()
		table.Timestamps()
	})
}

func createHeartbeatsTable(ctx context.Context) error {
	return schema.Create(ctx, "heartbeats", func(table *schema.Blueprint) {
		table.ID()
		table.Timestamp("ran_at").UseCurrent()
	})
}
