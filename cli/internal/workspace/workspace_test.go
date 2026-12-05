package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func createFakeRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	solDir := filepath.Join(root, "solutions")
	if err := os.MkdirAll(solDir, 0755); err != nil {
		t.Fatalf("creating solutions dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(solDir, "challenge.py"), []byte("# stub\n"), 0644); err != nil {
		t.Fatalf("writing challenge.py: %v", err)
	}
	return root
}

func TestFindRepoRoot(t *testing.T) {
	root := createFakeRepo(t)
	nested := filepath.Join(root, "solutions", "2018", "day18", "python")
	if err := os.MkdirAll(nested, 0755); err != nil {
		t.Fatalf("mkdir nested: %v", err)
	}

	got, err := FindRepoRoot(nested)
	if err != nil {
		t.Fatalf("FindRepoRoot failed: %v", err)
	}
	if got != root {
		t.Fatalf("FindRepoRoot = %q, want %q", got, root)
	}

	if _, err := FindRepoRoot(t.TempDir()); err == nil {
		t.Fatal("expected error when outside repository")
	}
}

func TestInferYearDay(t *testing.T) {
	root := createFakeRepo(t)

	dayTestsDir := filepath.Join(root, "solutions", "2018", "day18", "python", "tests")
	yearDir := filepath.Join(root, "solutions", "2024")
	inputsYearDir := filepath.Join(root, "solutions", "inputs", "2018")
	invalidDayDir := filepath.Join(root, "solutions", "2018", "day99")
	for _, dir := range []string{dayTestsDir, yearDir, inputsYearDir, invalidDayDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
	}

	tests := []struct {
		name     string
		dir      string
		wantYear int
		wantDay  int
	}{
		{name: "day nested dir", dir: dayTestsDir, wantYear: 2018, wantDay: 18},
		{name: "year dir only", dir: yearDir, wantYear: 2024, wantDay: 0},
		{name: "inputs dir ignored", dir: inputsYearDir, wantYear: 0, wantDay: 0},
		{name: "invalid day ignored", dir: invalidDayDir, wantYear: 2018, wantDay: 0},
		{name: "repo root", dir: root, wantYear: 0, wantDay: 0},
		{name: "outside repo", dir: t.TempDir(), wantYear: 0, wantDay: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			y, d := InferYearDay(tt.dir)
			if y != tt.wantYear || d != tt.wantDay {
				t.Fatalf("InferYearDay(%q) = (%d, %d), want (%d, %d)", tt.dir, y, d, tt.wantYear, tt.wantDay)
			}
		})
	}
}

func TestPathHelpers(t *testing.T) {
	root := "/repo"
	if got := SolutionYearDir(root, 2018); got != "/repo/solutions/2018" {
		t.Fatalf("SolutionYearDir = %q", got)
	}
	if got := SolutionDayRelPath(2018, 5); got != "solutions/2018/day05" {
		t.Fatalf("SolutionDayRelPath = %q", got)
	}
	if got := InputFilePath(root, 2018, 5); got != "/repo/solutions/inputs/2018/day05.txt" {
		t.Fatalf("InputFilePath = %q", got)
	}
	if got := PromptFilePath(root, 2018, 5, false); got != "/repo/solutions/inputs/2018/day05.md" {
		t.Fatalf("PromptFilePath md = %q", got)
	}
	if got := PromptFilePath(root, 2018, 5, true); got != "/repo/solutions/inputs/2018/day05.html" {
		t.Fatalf("PromptFilePath html = %q", got)
	}
}
