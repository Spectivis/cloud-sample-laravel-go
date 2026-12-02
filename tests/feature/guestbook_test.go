package feature_test

import (
	"net/url"
	"testing"

	"app/tests"
)

func TestTheGuestbookPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Guestbook")
}

func TestPostingAddsAnEntry(t *testing.T) {
	client := tests.New(t)

	form := url.Values{"name": {"Ada"}, "message": {"Hello"}}
	client.Post("/entries", form).AssertRedirect("/")
	client.Get("/").AssertOK().AssertSee("Hello")
}
