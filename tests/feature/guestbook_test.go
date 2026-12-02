package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/tests"
)

func TestTheGuestbookPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Guestbook")
}

func TestTheHealthCheckAnswers(t *testing.T) {
	client := tests.New(t)

	client.Get("/up").AssertOK()
}

func TestPostingAddsAnEntry(t *testing.T) {
	client := tests.New(t)

	form := url.Values{"name": {"Ada"}, "message": {"Hello"}}
	client.Post("/entries", form).AssertRedirect("/")
	client.Get("/").AssertOK().AssertSee("Hello")
}

func TestAnEntryNeedsANameAndAMessage(t *testing.T) {
	client := tests.New(t)

	client.Post("/entries", url.Values{"name": {"Ada"}}).AssertInvalid("message")
}

func TestAPhotoIsSavedOnThePublicDisk(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))

	client.Upload("/entries", url.Values{"name": {"Ada"}, "message": {"Look"}},
		webtest.FakeImage("photo", "pixel.png", 20, 20)).AssertRedirect("/")
	client.Get("/").AssertOK().AssertSee("photos/")
}

func TestAPhotoMustBeAnImage(t *testing.T) {
	client := tests.New(t)

	client.Upload("/entries", url.Values{"name": {"Ada"}, "message": {"Look"}},
		webtest.FakeFile("photo", "notes.pdf", 10)).AssertInvalid("photo")
}

func TestTheQueueWorkerMarksAnEntryProcessed(t *testing.T) {
	client := tests.New(t)

	client.Post("/entries", url.Values{"name": {"Ada"}, "message": {"Hello"}}).AssertRedirect("/")
	client.Get("/").AssertOK().AssertDontSee("processed_at&quot;:null")
}
