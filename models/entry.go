package models

import "time"

// Entry is one guestbook row. ProcessedAt is set by the queue worker after
// it handles the entry.
type Entry struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Message     string     `json:"message"`
	ProcessedAt *time.Time `json:"processed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
