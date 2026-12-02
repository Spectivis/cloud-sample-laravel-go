package models

import "time"

// Entry is one guestbook row. ProcessedAt is set by the queue worker after
// it handles the entry. PhotoPath is a path on the public disk.
type Entry struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Message     string     `json:"message"`
	PhotoPath   *string    `json:"photo_path"`
	ProcessedAt *time.Time `json:"processed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
