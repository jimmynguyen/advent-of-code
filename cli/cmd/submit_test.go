package cmd

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jimmynguyen/advent-of-code/cli/internal/prompt"
	"github.com/jimmynguyen/advent-of-code/cli/internal/submit"
)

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
			root := setupTestRootCmd(t, newSubmitWithOptions(submit.Options{}, prompt.Options{}, submit.PublishOptions{}))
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
	t.Chdir(t.TempDir())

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

	rootPos := setupTestRootCmd(t, newSubmitWithOptions(
		submit.Options{BaseURL: server.URL, HTTPClient: server.Client()},
		prompt.Options{BaseURL: server.URL, HTTPClient: server.Client()},
		submit.PublishOptions{},
	))
	rootPos.SetArgs([]string{"sub", "-y", "2018", "-d", "18", "-p", "1", "--fetch-prompt=false", "54321"})
	if err := rootPos.Execute(); err != nil {
		t.Fatalf("positional submit failed: %v", err)
	}
	if lastLevel != "1" || lastAnswer != "54321" {
		t.Fatalf("got level=%q answer=%q", lastLevel, lastAnswer)
	}

	rootFlag := setupTestRootCmd(t, newSubmitWithOptions(
		submit.Options{BaseURL: server.URL, HTTPClient: server.Client()},
		prompt.Options{BaseURL: server.URL, HTTPClient: server.Client()},
		submit.PublishOptions{},
	))
	rootFlag.SetArgs([]string{"submit", "-y", "2018", "-d", "18", "-p", "2", "-a", "999"})
	if err := rootFlag.Execute(); err != nil {
		t.Fatalf("flag submit failed: %v", err)
	}
	if lastLevel != "2" || lastAnswer != "999" {
		t.Fatalf("got level=%q answer=%q", lastLevel, lastAnswer)
	}
}

func TestSubmitCommandPart1ShowsPart2AndPart2SavesAndPublishes(t *testing.T) {
	t.Setenv("GIT_AUTHOR_NAME", "Test User")
	t.Setenv("GIT_AUTHOR_EMAIL", "test@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "Test User")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@example.com")

	runGit := func(dir string, args ...string) string {
		t.Helper()
		cmdArgs := args
		if dir != "" {
			cmdArgs = append([]string{"-C", dir}, args...)
		}
		out, err := exec.Command("git", cmdArgs...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %s failed: %v\n%s", strings.Join(cmdArgs, " "), err, string(out))
		}
		return strings.TrimSpace(string(out))
	}

	tmp := t.TempDir()
	inputsBare := filepath.Join(tmp, "inputs.git")
	parentBare := filepath.Join(tmp, "parent.git")
	runGit("", "init", "--bare", inputsBare)
	runGit("", "init", "--bare", parentBare)

	inputsSeed := filepath.Join(tmp, "inputs-seed")
	runGit("", "clone", inputsBare, inputsSeed)
	runGit(inputsSeed, "checkout", "-b", "main")
	if err := os.WriteFile(filepath.Join(inputsSeed, "README.md"), []byte("# inputs\n"), 0644); err != nil {
		t.Fatal(err)
	}
	runGit(inputsSeed, "add", "README.md")
	runGit(inputsSeed, "commit", "-m", "init inputs")
	runGit(inputsSeed, "push", "-u", "origin", "main")

	parentRepo := filepath.Join(tmp, "parent")
	runGit("", "clone", parentBare, parentRepo)
	runGit(parentRepo, "checkout", "-b", "main")
	if err := os.MkdirAll(filepath.Join(parentRepo, "solutions"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parentRepo, "solutions", "challenge.py"), []byte("# stub\n"), 0644); err != nil {
		t.Fatal(err)
	}
	runGit(parentRepo, "-c", "protocol.file.allow=always", "submodule", "add", inputsBare, "solutions/inputs")
	runGit(parentRepo, "add", ".")
	runGit(parentRepo, "commit", "-m", "init parent")
	runGit(parentRepo, "push", "-u", "origin", "main")

	daySolDir := filepath.Join(parentRepo, "solutions", "2018", "day18", "python")
	if err := os.MkdirAll(daySolDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(daySolDir, "day18.py"), []byte("print(1)\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(parentRepo, "solutions", "inputs", "2018"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parentRepo, "solutions", "inputs", "2018", "day18.txt"), []byte("grid"), 0644); err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/2018/day/18/answer" {
			_, _ = w.Write([]byte(`<article><p>That's the right answer!</p></article>`))
			return
		}
		if r.URL.Path == "/2018/day/18" {
			_, _ = w.Write([]byte(`
<article class="day-desc"><h2>--- Day 18 ---</h2><p>Part 1 statement.</p></article>
<article class="day-desc"><h2 id="part2">--- Part Two ---</h2><p>Part 2 statement.</p></article>
`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	t.Chdir(daySolDir)
	t.Setenv("AOC_SESSION", "env-secret")

	// Part 1: infers 2018 day 18 from CWD, prints Part 2 statement to stdout.
	var p1Out bytes.Buffer
	rootP1 := setupTestRootCmd(t, newSubmitWithOptions(
		submit.Options{BaseURL: server.URL, HTTPClient: server.Client()},
		prompt.Options{BaseURL: server.URL, HTTPClient: server.Client()},
		submit.PublishOptions{},
	))
	rootP1.SetOut(&p1Out)
	rootP1.SetArgs([]string{"submit", "-p", "1", "111"})
	if err := rootP1.Execute(); err != nil {
		t.Fatalf("part 1 submit failed: %v", err)
	}
	if !strings.Contains(p1Out.String(), "## --- Part Two ---") || !strings.Contains(p1Out.String(), "Part 2 statement.") {
		t.Fatalf("expected Part 2 printed on stdout, got:\n%s", p1Out.String())
	}
	if _, err := os.Stat(filepath.Join(parentRepo, "solutions", "inputs", "2018", "day18.md")); !os.IsNotExist(err) {
		t.Fatalf("did not expect day18.md saved after Part 1 submit")
	}

	// Part 2: saves full day18.md, commits/pushes submodule, and prompts/commits/pushes parent when approved.
	var p2Out bytes.Buffer
	rootP2 := setupTestRootCmd(t, newSubmitWithOptions(
		submit.Options{BaseURL: server.URL, HTTPClient: server.Client()},
		prompt.Options{BaseURL: server.URL, HTTPClient: server.Client()},
		submit.PublishOptions{},
	))
	rootP2.SetIn(strings.NewReader("y\n"))
	rootP2.SetOut(&p2Out)
	rootP2.SetArgs([]string{"submit", "-p", "2", "222"})
	if err := rootP2.Execute(); err != nil {
		t.Fatalf("part 2 submit failed: %v", err)
	}

	promptData, err := os.ReadFile(filepath.Join(parentRepo, "solutions", "inputs", "2018", "day18.md"))
	if err != nil {
		t.Fatalf("missing saved prompt day18.md: %v", err)
	}
	if !strings.Contains(string(promptData), "Part 1 statement.") || !strings.Contains(string(promptData), "Part 2 statement.") {
		t.Fatalf("saved prompt missing parts:\n%s", string(promptData))
	}

	if got := runGit(inputsBare, "log", "-1", "--pretty=%s", "main"); got != "feat: add 2018 day18 input and prompt" {
		t.Fatalf("unexpected inputs bare commit: %q", got)
	}
	if got := runGit(parentBare, "log", "-1", "--pretty=%s", "main"); got != "feat: complete 2018 day18 challenge" {
		t.Fatalf("unexpected parent bare commit: %q", got)
	}
}

func TestSubmitCommandAlreadyCompleted(t *testing.T) {
	t.Setenv("GIT_AUTHOR_NAME", "Test User")
	t.Setenv("GIT_AUTHOR_EMAIL", "test@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "Test User")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@example.com")

	var pageHTML string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/2018/day/18/answer":
			_, _ = w.Write([]byte(`<article><p>You don't seem to be solving the right level. Did you already complete it?</p></article>`))
		case "/2018/day/18":
			_, _ = w.Write([]byte(pageHTML))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	t.Setenv("AOC_SESSION", "env-secret")

	// 1. -p 1 when Part 1 is already solved and Part 2 is unlocked -> prints Part 2 & exits nil.
	t.Chdir(t.TempDir())
	pageHTML = `
		<article class="day-desc"><h2>--- Day 18 ---</h2><p>Part 1</p></article>
		<article class="day-desc"><h2 id="part2">--- Part Two ---</h2><p>Unlocked Part 2.</p></article>
	`
	var out1 bytes.Buffer
	root1 := setupTestRootCmd(t, newSubmitWithOptions(
		submit.Options{BaseURL: server.URL, HTTPClient: server.Client()},
		prompt.Options{BaseURL: server.URL, HTTPClient: server.Client()},
		submit.PublishOptions{},
	))
	root1.SetOut(&out1)
	root1.SetArgs([]string{"submit", "-y", "2018", "-d", "18", "-p", "1", "111"})
	if err := root1.Execute(); err != nil {
		t.Fatalf("expected nil on already-completed part 1 with part 2 unlocked, got: %v", err)
	}
	if !strings.Contains(out1.String(), "Unlocked Part 2.") || !strings.Contains(out1.String(), "aoc submit -p 2") {
		t.Fatalf("expected Part 2 & next-step hint in output, got:\n%s", out1.String())
	}

	// 2. -p 2 when Part 1 is NOT solved yet -> fails cleanly with SilenceUsage=true and helpful error.
	pageHTML = `<article class="day-desc"><h2>--- Day 18 ---</h2><p>Part 1</p></article>`
	var out2 bytes.Buffer
	subCmd2 := newSubmitWithOptions(
		submit.Options{BaseURL: server.URL, HTTPClient: server.Client()},
		prompt.Options{BaseURL: server.URL, HTTPClient: server.Client()},
		submit.PublishOptions{},
	)
	root2 := setupTestRootCmd(t, subCmd2)
	root2.SetOut(&out2)
	root2.SetArgs([]string{"submit", "-y", "2018", "-d", "18", "-p", "2", "222"})
	err := root2.Execute()
	if err == nil || !strings.Contains(err.Error(), "part 1 for 2018 day 18 must be solved before submitting part 2") {
		t.Fatalf("expected part 1 required error, got: %v", err)
	}
	if !subCmd2.SilenceUsage {
		t.Fatal("expected SilenceUsage to be true on runtime rejection")
	}
	if strings.Contains(out2.String(), "Usage:") {
		t.Fatalf("unexpected Usage output on runtime rejection:\n%s", out2.String())
	}

	// 3. -p 1 when both parts are already complete inside a repo -> saves day18.md and exits nil.
	repoRoot := createFakeRepoDir(t)
	dayDir := filepath.Join(repoRoot, "solutions", "2018", "day18", "python")
	if err := os.MkdirAll(dayDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dayDir)
	pageHTML = `
		<article class="day-desc"><h2>--- Day 18 ---</h2><p>Part 1</p></article>
		<article class="day-desc"><h2 id="part2">--- Part Two ---</h2><p>Part 2</p></article>
		<p class="day-success">Both parts of this puzzle are complete! They provide two gold stars: **</p>
	`
	var out3 bytes.Buffer
	root3 := setupTestRootCmd(t, newSubmitWithOptions(
		submit.Options{BaseURL: server.URL, HTTPClient: server.Client()},
		prompt.Options{BaseURL: server.URL, HTTPClient: server.Client()},
		submit.PublishOptions{},
	))
	root3.SetOut(&out3)
	root3.SetArgs([]string{"submit", "-p", "1", "--git=false", "111"})
	if err := root3.Execute(); err != nil {
		t.Fatalf("expected nil when both parts already complete, got: %v", err)
	}
	saved, err := os.ReadFile(filepath.Join(repoRoot, "solutions", "inputs", "2018", "day18.md"))
	if err != nil {
		t.Fatalf("expected day18.md saved when both parts complete: %v", err)
	}
	if !strings.Contains(string(saved), "Part 1") || !strings.Contains(string(saved), "Part 2") {
		t.Fatalf("unexpected saved prompt:\n%s", string(saved))
	}
}

