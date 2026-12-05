package submit

import (
	"context"
	stderrors "errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestParseResponse(t *testing.T) {
	tests := []struct {
		name        string
		html        string
		wantOutcome Outcome
		wantSubstr  string
	}{
		{
			name:        "correct",
			html:        `<main><article><p>That's the right answer! You are <span class="day-success">one gold star</span> closer to saving your vacation.</p></article></main>`,
			wantOutcome: OutcomeCorrect,
			wantSubstr:  "That's the right answer!",
		},
		{
			name:        "incorrect too high",
			html:        `<main><article><p>That's not the right answer; your answer is too high. If you're stuck, make sure you're using the full input data.</p></article></main>`,
			wantOutcome: OutcomeIncorrect,
			wantSubstr:  "too high",
		},
		{
			name:        "rate limited",
			html:        `<main><article><p>You gave an answer too recently; you have to wait after submitting an answer before trying again. You have 42s left to wait.</p></article></main>`,
			wantOutcome: OutcomeRateLimited,
			wantSubstr:  "42s left to wait",
		},
		{
			name:        "already completed",
			html:        `<main><article><p>You don't seem to be solving the right level. Did you already complete it?</p></article></main>`,
			wantOutcome: OutcomeAlreadyCompleted,
			wantSubstr:  "already complete",
		},
		{
			name:        "unknown",
			html:        `<main><article><p>Unexpected server notice.</p></article></main>`,
			wantOutcome: OutcomeUnknown,
			wantSubstr:  "Unexpected server notice.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := ParseResponse([]byte(tt.html))
			if err != nil {
				t.Fatalf("ParseResponse failed: %v", err)
			}
			if res.Outcome != tt.wantOutcome {
				t.Fatalf("Outcome = %q, want %q", res.Outcome, tt.wantOutcome)
			}
			if !strings.Contains(res.Message, tt.wantSubstr) {
				t.Fatalf("Message = %q, want substring %q", res.Message, tt.wantSubstr)
			}
		})
	}

	if _, err := ParseResponse([]byte(`<main><p>no article</p></main>`)); err == nil {
		t.Fatal("expected error when <article> is missing")
	}
}

func TestRun(t *testing.T) {
	var currentResp string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/2018/day/18/answer" || r.Method != http.MethodPost {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		cookie, err := r.Cookie("session")
		if err != nil || cookie.Value != "secret" {
			t.Errorf("unexpected cookie: %v, err=%v", cookie, err)
		}
		raw, _ := io.ReadAll(r.Body)
		vals, _ := url.ParseQuery(string(raw))
		if vals.Get("level") != "2" || vals.Get("answer") != "12345" {
			t.Errorf("unexpected form values: %v", vals)
		}
		_, _ = w.Write([]byte(currentResp))
	}))
	defer server.Close()

	opts := Options{
		BaseURL:       server.URL,
		SessionCookie: "secret",
		HTTPClient:    server.Client(),
	}

	currentResp = `<article><p>That's the right answer!</p></article>`
	res, err := Run(context.Background(), 2018, 18, 2, "12345", opts)
	if err != nil {
		t.Fatalf("expected nil error on correct answer, got %v", err)
	}
	if res.Outcome != OutcomeCorrect {
		t.Fatalf("Outcome = %q, want %q", res.Outcome, OutcomeCorrect)
	}

	currentResp = `<article><p>That's not the right answer; your answer is too low.</p></article>`
	res, err = Run(context.Background(), 2018, 18, 2, "12345", opts)
	if err == nil {
		t.Fatal("expected non-nil error on incorrect answer")
	}
	if res.Outcome != OutcomeIncorrect {
		t.Fatalf("Outcome = %q, want %q", res.Outcome, OutcomeIncorrect)
	}

	currentResp = `<article><p>You don't seem to be solving the right level. Did you already complete it?</p></article>`
	res, err = Run(context.Background(), 2018, 18, 2, "12345", opts)
	if !stderrors.Is(err, ErrAlreadyCompleted) {
		t.Fatalf("expected ErrAlreadyCompleted, got %v", err)
	}
	if res.Outcome != OutcomeAlreadyCompleted {
		t.Fatalf("Outcome = %q, want %q", res.Outcome, OutcomeAlreadyCompleted)
	}
}
