package jobs

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

// ProcessEntry marks a guestbook entry as processed. Saving the entry
// dispatches this job, and the queue worker runs it. With Reverb on, the
// worker then broadcasts that the entry is processed.
type ProcessEntry struct {
	EntryID int64 `json:"entry_id"`
}

func (j ProcessEntry) Handle(ctx context.Context) error {
	entry, err := model.Find[models.Entry](ctx, j.EntryID)
	if err != nil {
		return err
	}

	now := time.Now().UTC().Truncate(time.Second)
	if err := model.Update(ctx, &entry, db.Values{"processed_at": now}); err != nil {
		return err
	}

	return event.Dispatch(ctx, events.EntryProcessed{ID: entry.ID, ProcessedAt: now})
}
