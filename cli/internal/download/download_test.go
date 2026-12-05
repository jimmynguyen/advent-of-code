package download

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"sync/atomic"
	"testing"
)

func TestParseDays(t *testing.T) {
	tests := []struct {
		name    string
		spec    string
		want    []int
		wantErr bool
	}{
		{
			name: "single day",
			spec: "18",
			want: []int{18},
		},
		{
			name: "inclusive range",
			spec: "18-25",
			want: []int{18, 19, 20, 21, 22, 23, 24, 25},
		},
		{
			name: "mixed list and ranges with whitespace and duplicates",
			spec: " 20, 18-20 , 1-3, 18 ",
			want: []int{1, 2, 3, 18, 19, 20},
		},
		{
			name: "same start and end range",
			spec: "11-11",
			want: []int{11},
		},
		{
			name:    "empty",
			spec:    "   ",
			wantErr: true,
		},
		{
			name:    "empty token",
			spec:    "18,,19",
			wantErr: true,
		},
		{
			name:    "out of range low",
			spec:    "0-5",
			wantErr: true,
		},
		{
			name:    "out of range high",
			spec:    "20-26",
			wantErr: true,
		},
		{
			name:    "reversed range",
			spec:    "25-18",
			wantErr: true,
		},
		{
			name:    "malformed range",
			spec:    "1-2-3",
			wantErr: true,
		},
		{
			name:    "non-numeric",
			spec:    "abc",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseDays(tt.spec)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseDays(%q) error = %v, wantErr %v", tt.spec, err, tt.wantErr)
			}
			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("ParseDays(%q) = %v, want %v", tt.spec, got, tt.want)
			}
		})
	}
}

func TestRunDaySkipAndOverride(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path != "/2018/day/18/input" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		cookie, err := r.Cookie("session")
		if err != nil || cookie.Value != "test-session" {
			t.Errorf("unexpected session cookie: %v, err=%v", cookie, err)
		}
		_, _ = fmt.Fprint(w, "  new input data\n")
	}))
	defer server.Close()

	target := filepath.Join(t.TempDir(), "nested", "day18.txt")
	opts := Options{
		BaseURL:       server.URL,
		SessionCookie: "test-session",
		HTTPClient:    server.Client(),
	}

	if err := RunDay(context.Background(), 2018, 18, target, opts); err != nil {
		t.Fatalf("initial RunDay failed: %v", err)
	}
	if requests.Load() != 1 {
		t.Fatalf("expected 1 request, got %d", requests.Load())
	}

	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("failed reading output file: %v", err)
	}
	if string(got) != "  new input data" {
		t.Fatalf("unexpected content: %q", string(got))
	}

	// Write sentinel content to verify default skip does not overwrite or issue HTTP request.
	if err := os.WriteFile(target, []byte("keep me"), 0644); err != nil {
		t.Fatalf("failed writing sentinel file: %v", err)
	}

	if err := RunDay(context.Background(), 2018, 18, target, opts); err != nil {
		t.Fatalf("skip RunDay failed: %v", err)
	}
	if requests.Load() != 1 {
		t.Fatalf("expected skip to make 0 new requests, total=%d", requests.Load())
	}
	got, err = os.ReadFile(target)
	if err != nil {
		t.Fatalf("failed reading sentinel file: %v", err)
	}
	if string(got) != "keep me" {
		t.Fatalf("expected file to remain unchanged, got %q", string(got))
	}

	// With OverrideExisting=true and Raw=true, trailing newlines are also preserved.
	opts.OverrideExisting = true
	opts.Raw = true
	if err := RunDay(context.Background(), 2018, 18, target, opts); err != nil {
		t.Fatalf("override RunDay failed: %v", err)
	}
	if requests.Load() != 2 {
		t.Fatalf("expected 2 total requests, got %d", requests.Load())
	}
	got, err = os.ReadFile(target)
	if err != nil {
		t.Fatalf("failed reading overridden file: %v", err)
	}
	if string(got) != "  new input data\n" {
		t.Fatalf("expected raw overridden content, got %q", string(got))
	}
}

func TestRunBulk(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		switch r.URL.Path {
		case "/2018/day/18/input":
			_, _ = fmt.Fprint(w, "day18\n")
		case "/2018/day/20/input":
			_, _ = fmt.Fprint(w, "day20\n")
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	outDir := filepath.Join(t.TempDir(), "2018")
	if err := os.MkdirAll(outDir, 0755); err != nil {
		t.Fatalf("failed to create outDir: %v", err)
	}
	// Pre-populate day19 so it gets skipped by default.
	day19Path := filepath.Join(outDir, "day19.txt")
	if err := os.WriteFile(day19Path, []byte("existing-19"), 0644); err != nil {
		t.Fatalf("failed to write day19: %v", err)
	}

	opts := Options{
		BaseURL:       server.URL,
		SessionCookie: "test-session",
		HTTPClient:    server.Client(),
	}

	if err := RunBulk(context.Background(), 2018, []int{18, 19, 20}, outDir, opts); err != nil {
		t.Fatalf("RunBulk failed: %v", err)
	}
	if requests.Load() != 2 {
		t.Fatalf("expected 2 HTTP requests (day 19 skipped), got %d", requests.Load())
	}

	expected := map[string]string{
		"day18.txt": "day18",
		"day19.txt": "existing-19",
		"day20.txt": "day20",
	}
	for name, want := range expected {
		data, err := os.ReadFile(filepath.Join(outDir, name))
		if err != nil {
			t.Fatalf("failed reading %s: %v", name, err)
		}
		if string(data) != want {
			t.Fatalf("%s = %q, want %q", name, string(data), want)
		}
	}

	// Verify non-200 response returns an error.
	if err := RunBulk(context.Background(), 2018, []int{21}, outDir, opts); err == nil {
		t.Fatal("expected error on 404 response, got nil")
	}
}
