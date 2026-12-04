package cmd

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/jimmynguyen/advent-of-code/cli/internal/consts"
	"github.com/jimmynguyen/advent-of-code/cli/internal/submit"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newTestSubmitRootCmd(opts submit.Options) *cobra.Command {
	viper.Reset()
	root := &cobra.Command{Use: "aoc", SilenceErrors: true, SilenceUsage: true}
	root.AddCommand(newSubmitWithOptions(opts))
	root.PersistentFlags().StringP(consts.FlagSessionCookie, "s", "", "session cookie")
	_ = viper.BindPFlags(root.PersistentFlags())
	viper.SetEnvPrefix("aoc")
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
	viper.AutomaticEnv()
	return root
}

func TestSubmitCommandValidation(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{
			name:    "missing session",
			args:    []string{"submit", "-y", "2018", "-d", "18", "-p", "1", "42"},
			wantErr: "session",
		},
		{
			name:    "missing part",
			args:    []string{"submit", "-s", "abc", "-y", "2018", "-d", "18", "42"},
			wantErr: "part",
		},
		{
			name:    "invalid part",
			args:    []string{"submit", "-s", "abc", "-y", "2018", "-d", "18", "-p", "3", "42"},
			wantErr: "invalid --part",
		},
		{
			name:    "missing answer",
			args:    []string{"submit", "-s", "abc", "-y", "2018", "-d", "18", "-p", "1"},
			wantErr: "answer is required",
		},
		{
			name:    "both flag and positional answer",
			args:    []string{"submit", "-s", "abc", "-y", "2018", "-d", "18", "-p", "1", "-a", "42", "42"},
			wantErr: "cannot specify answer both",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := newTestSubmitRootCmd(submit.Options{})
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

func TestSubmitCommandExecution(t *testing.T) {
	var lastLevel, lastAnswer string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		vals, _ := url.ParseQuery(string(raw))
		lastLevel = vals.Get("level")
		lastAnswer = vals.Get("answer")
		_, _ = w.Write([]byte(`<article><p>That's the right answer!</p></article>`))
	}))
	defer server.Close()

	t.Setenv("AOC_SESSION", "env-secret")

	rootPos := newTestSubmitRootCmd(submit.Options{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	})
	rootPos.SetArgs([]string{"sub", "-y", "2018", "-d", "18", "-p", "1", "54321"})
	if err := rootPos.Execute(); err != nil {
		t.Fatalf("positional submit failed: %v", err)
	}
	if lastLevel != "1" || lastAnswer != "54321" {
		t.Fatalf("got level=%q answer=%q", lastLevel, lastAnswer)
	}

	rootFlag := newTestSubmitRootCmd(submit.Options{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	})
	rootFlag.SetArgs([]string{"submit", "-y", "2018", "-d", "18", "-p", "2", "-a", "999"})
	if err := rootFlag.Execute(); err != nil {
		t.Fatalf("flag submit failed: %v", err)
	}
	if lastLevel != "2" || lastAnswer != "999" {
		t.Fatalf("got level=%q answer=%q", lastLevel, lastAnswer)
	}
}
