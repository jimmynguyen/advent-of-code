package submit

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runTestGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmdArgs := args
	if dir != "" {
		cmdArgs = append([]string{"-C", dir}, args...)
	}
	cmd := exec.Command("git", cmdArgs...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s failed: %v\n%s", strings.Join(cmdArgs, " "), err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func setupTestRepos(t *testing.T) (parentRepo, parentBare, inputsBare string) {
	t.Helper()
	t.Setenv("GIT_AUTHOR_NAME", "Test User")
	t.Setenv("GIT_AUTHOR_EMAIL", "test@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "Test User")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@example.com")

	tmp := t.TempDir()
	inputsBare = filepath.Join(tmp, "inputs.git")
	parentBare = filepath.Join(tmp, "parent.git")
	runTestGit(t, "", "init", "--bare", inputsBare)
	runTestGit(t, "", "init", "--bare", parentBare)

	// Bootstrap inputs repo.
	inputsSeed := filepath.Join(tmp, "inputs-seed")
	runTestGit(t, "", "clone", inputsBare, inputsSeed)
	runTestGit(t, inputsSeed, "checkout", "-b", "main")
	if err := os.WriteFile(filepath.Join(inputsSeed, "README.md"), []byte("# inputs\n"), 0644); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, inputsSeed, "add", "README.md")
	runTestGit(t, inputsSeed, "commit", "-m", "init inputs")
	runTestGit(t, inputsSeed, "push", "-u", "origin", "main")

	// Bootstrap parent repo with inputs cloned as submodule (file:// allowed locally).
	parentRepo = filepath.Join(tmp, "parent")
	runTestGit(t, "", "clone", parentBare, parentRepo)
	runTestGit(t, parentRepo, "checkout", "-b", "main")
	if err := os.MkdirAll(filepath.Join(parentRepo, "solutions"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parentRepo, "solutions", "challenge.py"), []byte("# stub\n"), 0644); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, parentRepo, "-c", "protocol.file.allow=always", "submodule", "add", inputsBare, "solutions/inputs")
	runTestGit(t, parentRepo, "add", ".")
	runTestGit(t, parentRepo, "commit", "-m", "init parent")
	runTestGit(t, parentRepo, "push", "-u", "origin", "main")

	// Create target day files + unrelated WIP files in both repos to verify strict path scoping.
	if err := os.MkdirAll(filepath.Join(parentRepo, "solutions", "inputs", "2018"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parentRepo, "solutions", "inputs", "2018", "day18.txt"), []byte("grid"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parentRepo, "solutions", "inputs", "2018", "day18.md"), []byte("# Day 18"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parentRepo, "solutions", "inputs", "2018", "unrelated.txt"), []byte("keep untracked"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Join(parentRepo, "solutions", "2018", "day18", "python"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parentRepo, "solutions", "2018", "day18", "python", "day18.py"), []byte("print(1)\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(parentRepo, "solutions", "2023", "day10"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parentRepo, "solutions", "2023", "day10", "wip.py"), []byte("# wip"), 0644); err != nil {
		t.Fatal(err)
	}

	return parentRepo, parentBare, inputsBare
}

func TestPublishCompletedDayApproved(t *testing.T) {
	parentRepo, parentBare, inputsBare := setupTestRepos(t)

	var out bytes.Buffer
	err := PublishCompletedDay(context.Background(), parentRepo, 2018, 18, PublishOptions{
		In:  strings.NewReader("y\n"),
		Out: &out,
	})
	if err != nil {
		t.Fatalf("PublishCompletedDay failed: %v", err)
	}

	inputsMsg := runTestGit(t, inputsBare, "log", "-1", "--pretty=%s", "main")
	if inputsMsg != "feat: add 2018 day18 input and prompt" {
		t.Fatalf("unexpected inputs commit message: %q", inputsMsg)
	}

	parentMsg := runTestGit(t, parentBare, "log", "-1", "--pretty=%s", "main")
	if parentMsg != "feat: complete 2018 day18 challenge" {
		t.Fatalf("unexpected parent commit message: %q", parentMsg)
	}

	// Verify unrelated WIP files remained untracked in both repos and parent diff is clean.
	inputsStatus := runTestGit(t, filepath.Join(parentRepo, "solutions", "inputs"), "status", "--short")
	if inputsStatus != "?? 2018/unrelated.txt" {
		t.Fatalf("unexpected inputs status: %q", inputsStatus)
	}
	parentDiff := runTestGit(t, parentRepo, "diff", "--name-only")
	if parentDiff != "" {
		t.Fatalf("expected clean parent diff, got %q", parentDiff)
	}
	parentStatus := runTestGit(t, parentRepo, "status", "--short")
	if !strings.Contains(parentStatus, "?? solutions/2023/") || strings.Contains(parentStatus, "solutions/2018/day18") {
		t.Fatalf("unexpected parent status: %q", parentStatus)
	}
}

func TestPublishCompletedDayDeclinedParent(t *testing.T) {
	parentRepo, parentBare, inputsBare := setupTestRepos(t)
	initialParentHead := runTestGit(t, parentBare, "rev-parse", "main")

	var out bytes.Buffer
	err := PublishCompletedDay(context.Background(), parentRepo, 2018, 18, PublishOptions{
		In:  strings.NewReader("n\n"),
		Out: &out,
	})
	if err != nil {
		t.Fatalf("PublishCompletedDay failed: %v", err)
	}

	inputsMsg := runTestGit(t, inputsBare, "log", "-1", "--pretty=%s", "main")
	if inputsMsg != "feat: add 2018 day18 input and prompt" {
		t.Fatalf("expected inputs submodule to push even when parent declined, got %q", inputsMsg)
	}

	afterParentHead := runTestGit(t, parentBare, "rev-parse", "main")
	if afterParentHead != initialParentHead {
		t.Fatalf("expected parent remote to remain unchanged, got %s != %s", afterParentHead, initialParentHead)
	}
	if !strings.Contains(out.String(), "Skipped parent commit/push") {
		t.Fatalf("expected skip guidance in output, got:\n%s", out.String())
	}
}

func TestPublishCompletedDayAutoYes(t *testing.T) {
	parentRepo, parentBare, _ := setupTestRepos(t)

	var out bytes.Buffer
	err := PublishCompletedDay(context.Background(), parentRepo, 2018, 18, PublishOptions{
		In:  strings.NewReader(""),
		Out: &out,
		Yes: true,
	})
	if err != nil {
		t.Fatalf("PublishCompletedDay with Yes failed: %v", err)
	}

	parentMsg := runTestGit(t, parentBare, "log", "-1", "--pretty=%s", "main")
	if parentMsg != "feat: complete 2018 day18 challenge" {
		t.Fatalf("unexpected parent commit message with Yes=true: %q", parentMsg)
	}
}
