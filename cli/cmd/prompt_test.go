package cmd

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jimmynguyen/advent-of-code/cli/internal/consts"
	"github.com/jimmynguyen/advent-of-code/cli/internal/prompt"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newTestPromptRootCmd(opts prompt.Options) *cobra.Command {
	viper.Reset()
	root := &cobra.Command{Use: "aoc", SilenceErrors: true, SilenceUsage: true}
	root.AddCommand(newPromptWithOptions(opts))
	root.PersistentFlags().StringP(consts.FlagSessionCookie, "s", "", "session cookie")
	_ = viper.BindPFlags(root.PersistentFlags())
	viper.SetEnvPrefix("aoc")
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
	viper.AutomaticEnv()
	return root
}

func TestPromptCommandValidation(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{
			name:    "invalid part",
			args:    []string{"prompt", "-y", "2018", "-d", "18", "--part", "3"},
			wantErr: "invalid --part",
		},
		{
			name:    "part 2 without session",
			args:    []string{"prompt", "-y", "2018", "-d", "18", "--part", "2"},
			wantErr: "requires a session cookie",
		},
		{
			name:    "bulk missing output-dir",
			args:    []string{"prompt", "-y", "2018", "--days", "18-20"},
			wantErr: "--output-dir (-o) is required",
		},
		{
			name:    "bulk with explicit day",
			args:    []string{"prompt", "-y", "2018", "-d", "18", "--days", "18-20", "-o", "dir"},
			wantErr: "cannot specify both --days and --day",
		},
		{
			name:    "bulk with file-path",
			args:    []string{"prompt", "-y", "2018", "--days", "18-20", "-p", "out.md", "-o", "dir"},
			wantErr: "cannot specify both --days and --file-path",
		},
		{
			name:    "single-day with output-dir",
			args:    []string{"prompt", "-y", "2018", "-d", "18", "-o", "dir"},
			wantErr: "cannot specify --output-dir without --days",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := newTestPromptRootCmd(prompt.Options{})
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

func TestPromptCommandExecution(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<article class="day-desc"><h2>--- Day 18 ---</h2><p>Hello <em>world</em>.</p></article>`))
	}))
	defer server.Close()

	var buf bytes.Buffer
	root := newTestPromptRootCmd(prompt.Options{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
		Writer:     &buf,
	})
	root.SetArgs([]string{"p", "-y", "2018", "-d", "18"})
	if err := root.Execute(); err != nil {
		t.Fatalf("stdout prompt failed: %v", err)
	}
	if !strings.Contains(buf.String(), "## --- Day 18 ---") || !strings.Contains(buf.String(), "**world**") {
		t.Fatalf("unexpected stdout output:\n%s", buf.String())
	}

	outDir := t.TempDir()
	rootBulk := newTestPromptRootCmd(prompt.Options{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	})
	rootBulk.SetArgs([]string{"prompt", "-y", "2018", "--days", "18-19", "-o", outDir, "--delay", "0s"})
	if err := rootBulk.Execute(); err != nil {
		t.Fatalf("bulk prompt failed: %v", err)
	}
	for _, name := range []string{"day18.md", "day19.md"} {
		data, err := os.ReadFile(filepath.Join(outDir, name))
		if err != nil {
			t.Fatalf("reading %s: %v", name, err)
		}
		if !strings.Contains(string(data), "## --- Day 18 ---") {
			t.Fatalf("unexpected file content in %s:\n%s", name, string(data))
		}
	}
}
