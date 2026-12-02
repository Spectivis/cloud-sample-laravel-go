package jobs

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ProcessEntry marks a guestbook entry as processed. Saving the entry
// dispatches this job, and the queue worker runs it.
type ProcessEntry struct {
	EntryID int64 `json:"entry_id"`
}

func (j ProcessEntry) Handle(ctx context.Context) error {
	entry, err := model.Find[models.Entry](ctx, j.EntryID)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	return model.Update(ctx, &entry, db.Values{"processed_at": now})
}

