package cmd

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jimmynguyen/advent-of-code/cli/internal/download"
)

func TestInitializeCommandValidation(t *testing.T) {
	tests := []struct {
		name    string
		outside bool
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
		{
			name:    "download without session",
			args:    []string{"initialize", "-y", "2018", "-d", "18", "--download"},
			wantErr: "session",
		},
		{
			name:    "download outside repo",
			outside: true,
			args:    []string{"initialize", "-s", "abc", "-y", "2018", "-d", "18", "-o", t.TempDir(), "--download"},
			wantErr: "--download requires running inside the repository",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.outside {
				t.Chdir(t.TempDir())
			}
			root := setupTestRootCmd(t, newInitializeWithOptions(download.Options{}))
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
	root := setupTestRootCmd(t, newInitializeWithOptions(download.Options{}))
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
	rootGo := setupTestRootCmd(t, newInitializeWithOptions(download.Options{}))
	rootGo.SetArgs([]string{"init", "-y", "2018", "-d", "18", "-l", "go", "-o", yearDir})
	if err := rootGo.Execute(); err != nil {
		t.Fatalf("single-day go init failed: %v", err)
	}

	goFile := filepath.Join(yearDir, "day18", "go", "day18.go")
	if _, err := os.Stat(goFile); err != nil {
		t.Fatalf("missing %s: %v", goFile, err)
	}
}

func TestInitializeCommandWithDownloadAndCWDInference(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, "input:%s\n", r.URL.Path)
	}))
	defer server.Close()

	repoRoot := createFakeRepoDir(t)
	yearDir := filepath.Join(repoRoot, "solutions", "2018")
	if err := os.MkdirAll(yearDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(yearDir)
	t.Setenv("AOC_SESSION", "env-secret")

	// Infers -y 2018 from CWD, scaffolds day18, and downloads solutions/inputs/2018/day18.txt.
	root := setupTestRootCmd(t, newInitializeWithOptions(download.Options{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	}))
	root.SetArgs([]string{"init", "-d", "18", "--download"})
	if err := root.Execute(); err != nil {
		t.Fatalf("init --download failed: %v", err)
	}

	pyFile := filepath.Join(yearDir, "day18", "python", "day18.py")
	if _, err := os.Stat(pyFile); err != nil {
		t.Fatalf("missing scaffold file %s: %v", pyFile, err)
	}
	inFile := filepath.Join(repoRoot, "solutions", "inputs", "2018", "day18.txt")
	got, err := os.ReadFile(inFile)
	if err != nil {
		t.Fatalf("missing downloaded input %s: %v", inFile, err)
	}
	if string(got) != "input:/2018/day/18/input" {
		t.Fatalf("input content = %q", string(got))
	}
}
