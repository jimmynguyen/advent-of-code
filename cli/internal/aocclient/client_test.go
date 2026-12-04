package aocclient

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/jimmynguyen/advent-of-code/cli/internal/consts"
)

func TestClientGetAndPostForm(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != consts.DefaultUserAgent {
			t.Errorf("User-Agent = %q, want %q", r.Header.Get("User-Agent"), consts.DefaultUserAgent)
		}

		switch r.URL.Path {
		case "/2018/day/18/input":
			if r.Method != http.MethodGet {
				t.Errorf("method = %s, want GET", r.Method)
			}
			cookie, err := r.Cookie("session")
			if err != nil || cookie.Value != "secret" {
				t.Errorf("cookie = %v, err=%v", cookie, err)
			}
			_, _ = w.Write([]byte("input-data"))
		case "/2018/day/18":
			if _, err := r.Cookie("session"); err == nil {
				t.Errorf("expected no session cookie when SessionCookie is empty")
			}
			_, _ = w.Write([]byte("public-prompt"))
		case "/2018/day/18/answer":
			if r.Method != http.MethodPost {
				t.Errorf("method = %s, want POST", r.Method)
			}
			if r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
				t.Errorf("Content-Type = %q", r.Header.Get("Content-Type"))
			}
			raw, _ := io.ReadAll(r.Body)
			vals, err := url.ParseQuery(string(raw))
			if err != nil {
				t.Fatalf("ParseQuery failed: %v", err)
			}
			if vals.Get("level") != "1" || vals.Get("answer") != "42" {
				t.Errorf("unexpected form values: %v", vals)
			}
			_, _ = w.Write([]byte("ok"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	authClient := Client{
		BaseURL:       server.URL,
		SessionCookie: "secret",
		HTTPClient:    server.Client(),
	}

	got, err := authClient.Get(context.Background(), "/2018/day/18/input")
	if err != nil || string(got) != "input-data" {
		t.Fatalf("Get input = %q, err=%v", string(got), err)
	}

	gotPost, err := authClient.PostForm(context.Background(), "/2018/day/18/answer", url.Values{
		"level":  {"1"},
		"answer": {"42"},
	})
	if err != nil || string(gotPost) != "ok" {
		t.Fatalf("PostForm = %q, err=%v", string(gotPost), err)
	}

	anonClient := Client{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	}
	gotPub, err := anonClient.Get(context.Background(), "/2018/day/18")
	if err != nil || string(gotPub) != "public-prompt" {
		t.Fatalf("Get prompt = %q, err=%v", string(gotPub), err)
	}

	if _, err := anonClient.Get(context.Background(), "/missing"); err == nil {
		t.Fatal("expected error for 404 response")
	}
}
