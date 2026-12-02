package commands

import (
	"context"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/db"
)

// RecordHeartbeat records the time the scheduler last ran. The guestbook
// page shows the latest heartbeat.
type RecordHeartbeat struct{}

func (*RecordHeartbeat) Name() string { return "app:record-heartbeat" }

func (*RecordHeartbeat) Description() string { return "Record the time the scheduler last ran" }

func (*RecordHeartbeat) Run(ctx context.Context, c *console.Console) error {
	now := time.Now().UTC().Truncate(time.Second)
	if err := db.Table("heartbeats").Insert(ctx, db.Values{"ran_at": now}); err != nil {
		return err
	}

	// Keep only recent heartbeats.
	_, err := db.Table("heartbeats").Where("ran_at", "<", now.Add(-24*time.Hour)).Delete(ctx)
	if err != nil {
		return err
	}

	c.Line("Heartbeat recorded.")

	return nil
}
