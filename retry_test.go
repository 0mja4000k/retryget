package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestGetRetriesUntilSuccess(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&hits, 1) < 3 {
			http.Error(w, "busy", http.StatusServiceUnavailable)
			return
		}
		_, _ = io.WriteString(w, "ok")
	}))
	defer srv.Close()

	var slept []time.Duration
	g := Getter{
		Client:    srv.Client(),
		Attempts:  4,
		BaseDelay: 10 * time.Millisecond,
		MaxDelay:  25 * time.Millisecond,
		Out:       io.Discard,
		Sleep: func(ctx context.Context, d time.Duration) error {
			slept = append(slept, d)
			return nil
		},
	}
	if err := g.Get(context.Background(), srv.URL); err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Fatalf("hits = %d, want 3", hits)
	}
	if len(slept) != 2 || slept[0] != 10*time.Millisecond || slept[1] != 20*time.Millisecond {
		t.Fatalf("sleeps = %v", slept)
	}
}

func TestGetStopsOnClientError(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		http.NotFound(w, r)
	}))
	defer srv.Close()

	slept := 0
	g := Getter{
		Client:    srv.Client(),
		Attempts:  4,
		BaseDelay: time.Millisecond,
		MaxDelay:  time.Millisecond,
		Out:       io.Discard,
		Sleep: func(ctx context.Context, d time.Duration) error {
			slept++
			return nil
		},
	}
	if err := g.Get(context.Background(), srv.URL); err == nil {
		t.Fatal("expected an error")
	}
	if hits != 1 {
		t.Fatalf("hits = %d, want 1", hits)
	}
	if slept != 0 {
		t.Fatalf("slept = %d, want 0", slept)
	}
}

func TestBackoffCap(t *testing.T) {
	g := Getter{BaseDelay: 10 * time.Millisecond, MaxDelay: 15 * time.Millisecond}
	if got := g.backoff(1); got != 10*time.Millisecond {
		t.Fatalf("backoff(1) = %s", got)
	}
	if got := g.backoff(2); got != 15*time.Millisecond {
		t.Fatalf("backoff(2) = %s", got)
	}
	if got := g.backoff(5); got != 15*time.Millisecond {
		t.Fatalf("backoff(5) = %s", got)
	}
}

func TestReadURLs(t *testing.T) {
	got, err := readURLs(strings.NewReader("# comment\n\nhttps://sqlite.org/backup.html\n https://sqlite.org/howtocorrupt.html \n"))
	if err != nil {
		t.Fatal(err)
	}
	want := "https://sqlite.org/backup.html|https://sqlite.org/howtocorrupt.html"
	if strings.Join(got, "|") != want {
		t.Fatalf("urls = %v", got)
	}
}
