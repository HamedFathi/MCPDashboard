package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"testing/synctest"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

type registryTransport func(*http.Request) (*http.Response, error)

func (f registryTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCatalogLoadMoreContinuesTheLoadedSearch(t *testing.T) {
	var requests []url.Values
	original := http.DefaultTransport
	defer func() { http.DefaultTransport = original }()
	http.DefaultTransport = registryTransport(func(r *http.Request) (*http.Response, error) {
		q := r.URL.Query()
		requests = append(requests, q)
		body := fmt.Sprintf(`{"servers":[{"server":{"name":"example/%s"}}],"metadata":{"nextCursor":"after-%s"}}`, q.Get("search"), q.Get("search"))
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})
	app := test.NewApp()
	defer app.Quit()
	d := buildDesktop(app, fixture(t))
	defer d.window.Close()

	var query *widget.Entry
	buttons := map[string]*widget.Button{}
	for _, o := range test.LaidOutObjects(d.catalogContent()) {
		switch o := o.(type) {
		case *widget.Entry:
			query = o
		case *widget.Button:
			buttons[o.Text] = o
		}
	}
	search, more := buttons["Search registry"], buttons["Load more"]
	if query == nil || search == nil || more == nil {
		t.Fatal("catalog controls unavailable")
	}
	synctest.Test(t, func(t *testing.T) {
		query.SetText("github")
		test.Tap(search)
		synctest.Wait() // the page is loaded and its UI update has finished
		if len(requests) != 1 || more.Disabled() {
			t.Fatalf("search did not load a page with more results: %v", requests)
		}

		query.SetText("slack") // edited, but not submitted
		test.Tap(more)
		synctest.Wait()
		if len(requests) != 2 {
			t.Fatalf("Load more did not request one page: %v", requests)
		}
		if q := requests[1]; q.Get("cursor") != "after-github" || q.Get("search") != "github" {
			t.Fatalf("Load more requested search %q with cursor %q; want search \"github\" with its own cursor", q.Get("search"), q.Get("cursor"))
		}
	})
}

func TestCatalogLoadMoreKeepsTheLoadedSearchAfterAFailedSearch(t *testing.T) {
	var requests []url.Values
	original := http.DefaultTransport
	defer func() { http.DefaultTransport = original }()
	http.DefaultTransport = registryTransport(func(r *http.Request) (*http.Response, error) {
		q := r.URL.Query()
		requests = append(requests, q)
		status := http.StatusOK
		if q.Get("search") == "slack" {
			status = http.StatusServiceUnavailable
		}
		body := `{"servers":[{"server":{"name":"example/github"}}],"metadata":{"nextCursor":"after-github"}}`
		return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})
	app := test.NewApp()
	defer app.Quit()
	d := buildDesktop(app, fixture(t))
	defer d.window.Close()

	var query *widget.Entry
	buttons := map[string]*widget.Button{}
	for _, o := range test.LaidOutObjects(d.catalogContent()) {
		switch o := o.(type) {
		case *widget.Entry:
			query = o
		case *widget.Button:
			buttons[o.Text] = o
		}
	}
	search, more := buttons["Search registry"], buttons["Load more"]
	if query == nil || search == nil || more == nil {
		t.Fatal("catalog controls unavailable")
	}
	synctest.Test(t, func(t *testing.T) {
		for _, text := range []string{"github", "slack"} {
			query.SetText(text)
			test.Tap(search)
			synctest.Wait()
		}
		if len(requests) != 2 || more.Disabled() {
			t.Fatalf("failed search did not leave the loaded page available: %v", requests)
		}

		test.Tap(more)
		synctest.Wait()
		if len(requests) != 3 {
			t.Fatalf("Load more did not request one page: %v", requests)
		}
		if q := requests[2]; q.Get("cursor") != "after-github" || q.Get("search") != "github" {
			t.Fatalf("Load more requested search %q with cursor %q; want search \"github\" with its own cursor", q.Get("search"), q.Get("cursor"))
		}
	})
}
