package guestbook

import (
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
)

type heartbeatRow struct {
	RanAt time.Time `json:"ran_at"`
}

// StoreEntry is the guestbook form. The photo is optional and up to 2 MB.
type StoreEntry struct {
	Name    string      `json:"name"`
	Message string      `json:"message"`
	Photo   *web.Upload `json:"photo"`
}

func (f *StoreEntry) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
		rule.Field(&f.Message, rule.Required, rule.Max(500)),
		rule.Field(&f.Photo, rule.Image, rule.Max(2048)),
	)
}

// Show renders the guestbook: the latest entries, the last heartbeat and
// what the browser needs to connect to Reverb.
func Show(r *web.Request) *web.Response {
	ctx := r.Context()

	entries, err := model.Query[models.Entry]().OrderByDesc("id").Limit(20).Get(ctx)
	if err != nil {
		return web.Fail(err)
	}

	var heartbeatAt *string
	if hb, err := db.Table("heartbeats").Latest("id").First[heartbeatRow](ctx); err == nil {
		formatted := hb.RanAt.UTC().Format("15:04")
		heartbeatAt = &formatted
	}

	return inertia.Render("Guestbook", inertia.Props{
		"entries":   entries,
		"heartbeat": heartbeatAt,
		"host":      r.Host,
		"reverb":    reverbClient(config.From(r)),
		"versions": map[string]string{
			"framework": "Laravel Go " + laravel.Version,
			"runtime":   "Go " + strings.TrimPrefix(runtime.Version(), "go"),
		},
	})
}

// Store saves an entry and its photo, and queues the job that marks it processed.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreEntry]()
	if err != nil {
		return web.Fail(err)
	}

	entry := models.Entry{Name: form.Name, Message: form.Message}
	if form.Photo != nil {
		path, err := form.Photo.Store(r, storage.Use("public"), "photos")
		if err != nil {
			return web.Fail(err)
		}
		entry.PhotoPath = &path
	}

	if err := model.Create(r.Context(), &entry); err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r.Context(), jobs.ProcessEntry{EntryID: entry.ID}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/").WithStatus(http.StatusSeeOther)
}

// reverbSettings is what the page gives the browser. It is nil while
// broadcasting is off.
type reverbSettings struct {
	Key    string `json:"key"`
	Host   string `json:"host"`
	Port   string `json:"port"`
	Scheme string `json:"scheme"`
}

// reverbClient reads the VITE_REVERB_* values, which hold the address browsers
// use. The REVERB_* values point the app at Reverb inside its own instance.
func reverbClient(cfg *config.Config) *reverbSettings {
	key := os.Getenv("VITE_REVERB_APP_KEY")
	host := os.Getenv("VITE_REVERB_HOST")
	if cfg.Broadcasting.Connection != "reverb" || key == "" || host == "" {
		return nil
	}

	port, scheme := os.Getenv("VITE_REVERB_PORT"), os.Getenv("VITE_REVERB_SCHEME")
	if port == "" {
		port = "443"
	}
	if scheme == "" {
		scheme = "https"
	}

	return &reverbSettings{Key: key, Host: host, Port: port, Scheme: scheme}
}
