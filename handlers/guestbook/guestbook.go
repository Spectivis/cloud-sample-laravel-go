package guestbook

import (
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
)

type heartbeatRow struct {
	RanAt time.Time `json:"ran_at"`
}

// Show renders the guestbook: the latest entries and the last heartbeat.
func Show(r *web.Request) *web.Response {
	ctx := r.Context()

	entries, err := model.Query[models.Entry]().OrderByDesc("id").Limit(20).Get(ctx)
	if err != nil {
		return web.Fail(err)
	}

	var heartbeatAt *string
	if hb, err := db.Table("heartbeats").Latest("id").First[heartbeatRow](ctx); err == nil {
		formatted := hb.RanAt.UTC().Format("Jan 2, 15:04")
		heartbeatAt = &formatted
	}

	return inertia.Render("Guestbook", inertia.Props{
		"entries":   entries,
		"heartbeat": heartbeatAt,
	})
}

// Store saves an entry and queues the job that marks it processed.
func Store(r *web.Request) *web.Response {
	name := strings.TrimSpace(r.FormValue("name"))
	message := strings.TrimSpace(r.FormValue("message"))
	if name == "" || message == "" || len(name) > 80 || len(message) > 500 {
		return web.Invalid("name", "Name and message are required.")
	}

	entry := models.Entry{Name: name, Message: message}
	if err := model.Create(r.Context(), &entry); err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r.Context(), jobs.ProcessEntry{EntryID: entry.ID}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/").WithStatus(http.StatusSeeOther)
}
