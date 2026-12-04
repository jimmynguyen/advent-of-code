package cmd

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jimmynguyen/advent-of-code/cli/internal/consts"
	"github.com/jimmynguyen/advent-of-code/cli/internal/download"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newTestRootCmd(opts download.Options) *cobra.Command {
	viper.Reset()
	root := &cobra.Command{Use: "aoc", SilenceErrors: true, SilenceUsage: true}
	root.AddCommand(newDownloadWithOptions(opts))
	root.PersistentFlags().StringP(consts.FlagSessionCookie, "s", "", "session cookie")
	_ = viper.BindPFlags(root.PersistentFlags())
	viper.SetEnvPrefix("aoc")
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
	viper.AutomaticEnv()
	return root
}

func TestDownloadCommandValidation(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		args    []string
		wantErr string
	}{
		{
			name:    "missing session",
			args:    []string{"download", "-y", "2018", "-d", "17", "-p", "out.txt"},
			wantErr: "session",
		},
		{
			name:    "single-day missing file-path",
			args:    []string{"download", "-s", "abc", "-y", "2018", "-d", "17"},
			wantErr: "--file-path (-p) is required",
		},
		{
			name:    "bulk missing output-dir",
			args:    []string{"download", "-s", "abc", "-y", "2018", "--days", "18-25"},
			wantErr: "--output-dir (-o) is required",
		},
		{
			name:    "bulk with explicit day",
			args:    []string{"download", "-s", "abc", "-y", "2018", "-d", "18", "--days", "18-25", "-o", "dir"},
			wantErr: "cannot specify both --days and --day",
		},
		{
			name:    "bulk with file-path",
			args:    []string{"download", "-s", "abc", "-y", "2018", "--days", "18-25", "-p", "out.txt", "-o", "dir"},
			wantErr: "cannot specify both --days and --file-path",
		},
		{
			name:    "single-day with output-dir",
			args:    []string{"download", "-s", "abc", "-y", "2018", "-d", "18", "-p", "out.txt", "-o", "dir"},
			wantErr: "cannot specify --output-dir without --days",
		},
		{
			name:    "negative delay",
			args:    []string{"download", "-s", "abc", "-y", "2018", "--days", "18-19", "-o", "dir", "--delay", "-1s"},
			wantErr: "invalid --delay",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			root := newTestRootCmd(download.Options{})
			root.SetArgs(tt.args)
			err := root.Execute()
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %q, want substring %q", err.Error(), tt.wantErr)
			}
		})
	}
}

func TestDownloadCommandExecutionWithEnvSession(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session")
		if err != nil || cookie.Value != "env-secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = fmt.Fprintf(w, "payload:%s\n", r.URL.Path)
	}))
	defer server.Close()

	t.Setenv("AOC_SESSION", "env-secret")
	outDir := t.TempDir()

	// Pre-create day19 to verify default skip behavior via CLI flags.
	day19Path := filepath.Join(outDir, "day19.txt")
	if err := os.WriteFile(day19Path, []byte("keep-day19"), 0644); err != nil {
		t.Fatalf("failed writing day19: %v", err)
	}

	root := newTestRootCmd(download.Options{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	})
	root.SetArgs([]string{
		"download",
		"-y", "2018",
		"--days", "18-20",
		"-o", outDir,
		"--delay", "0s",
	})

	if err := root.Execute(); err != nil {
		t.Fatalf("bulk command failed: %v", err)
	}

	got18, err := os.ReadFile(filepath.Join(outDir, "day18.txt"))
	if err != nil {
		t.Fatalf("reading day18.txt: %v", err)
	}
	if string(got18) != "payload:/2018/day/18/input" {
		t.Fatalf("day18.txt = %q", string(got18))
	}

	got19, err := os.ReadFile(day19Path)
	if err != nil {
		t.Fatalf("reading day19.txt: %v", err)
	}
	if string(got19) != "keep-day19" {
		t.Fatalf("day19.txt = %q, expected keep-day19", string(got19))
	}

	// Re-run with --override-existing to overwrite day19.txt.
	rootOverride := newTestRootCmd(download.Options{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	})
	rootOverride.SetArgs([]string{
		"download",
		"-y", "2018",
		"--days", "19",
		"-o", outDir,
		"--override-existing",
	})
	if err := rootOverride.Execute(); err != nil {
		t.Fatalf("override command failed: %v", err)
	}

	got19Override, err := os.ReadFile(day19Path)
	if err != nil {
		t.Fatalf("reading overridden day19.txt: %v", err)
	}
	if string(got19Override) != "payload:/2018/day/19/input" {
		t.Fatalf("overridden day19.txt = %q", string(got19Override))
	}
}
