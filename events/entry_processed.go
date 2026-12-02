package events

import (
	"time"

	"go.laravel.com/broadcast"
)

// EntryProcessed is sent over Reverb when the queue worker has processed an
// entry, so an open guestbook page marks it processed without a reload.
type EntryProcessed struct {
	ID          int64     `json:"id"`
	ProcessedAt time.Time `json:"processed_at"`
}

func (EntryProcessed) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Public("guestbook")}
}

func (EntryProcessed) BroadcastAs() string { return "entry.processed" }

// BroadcastNow publishes from the worker right away, with no second queued job.
func (EntryProcessed) BroadcastNow() bool { return true }
