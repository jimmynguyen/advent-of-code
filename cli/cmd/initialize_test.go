package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitializeCommandValidation(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{
			name:    "invalid year",
			args:    []string{"initialize", "-y", "2010", "-d", "1", "-o", t.TempDir()},
			wantErr: "invalid --year",
		},
		{
			name:    "invalid day",
			args:    []string{"initialize", "-y", "2018", "-d", "26", "-o", t.TempDir()},
			wantErr: "invalid --day",
		},
		{
			name:    "invalid language",
			args:    []string{"initialize", "-y", "2018", "-d", "18", "-l", "rust", "-o", t.TempDir()},
			wantErr: "unsupported language",
		},
		{
			name:    "days and explicit day conflict",
			args:    []string{"initialize", "-y", "2018", "-d", "18", "--days", "18-20", "-o", t.TempDir()},
			wantErr: "cannot specify both --days and --day",
		},
		{
			name:    "invalid days range",
			args:    []string{"initialize", "-y", "2018", "--days", "25-18", "-o", t.TempDir()},
			wantErr: "invalid day range",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := New()
			root.SilenceErrors = true
			root.SilenceUsage = true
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

func TestInitializeCommandExecution(t *testing.T) {
	yearDir := t.TempDir()

	// Default language is python; bulk init days 18-19 via 'init' alias.
	root := New()
	root.SilenceErrors = true
	root.SilenceUsage = true
	root.SetArgs([]string{"init", "-y", "2018", "--days", "18-19", "-o", yearDir})
	if err := root.Execute(); err != nil {
		t.Fatalf("bulk python init failed: %v", err)
	}

	for _, day := range []string{"day18", "day19"} {
		pyFile := filepath.Join(yearDir, day, "python", day+".py")
		if _, err := os.Stat(pyFile); err != nil {
			t.Fatalf("missing %s: %v", pyFile, err)
		}
	}

	// Single-day Go init into the same day18 folder without disturbing python/.
	rootGo := New()
	rootGo.SilenceErrors = true
	rootGo.SilenceUsage = true
	rootGo.SetArgs([]string{"init", "-y", "2018", "-d", "18", "-l", "go", "-o", yearDir})
	if err := rootGo.Execute(); err != nil {
		t.Fatalf("single-day go init failed: %v", err)
	}

	goFile := filepath.Join(yearDir, "day18", "go", "day18.go")
	if _, err := os.Stat(goFile); err != nil {
		t.Fatalf("missing %s: %v", goFile, err)
	}
}
