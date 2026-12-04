package initialize

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseLanguage(t *testing.T) {
	tests := []struct {
		raw     string
		want    Language
		wantErr bool
	}{
		{raw: "python", want: LanguagePython},
		{raw: "PY", want: LanguagePython},
		{raw: " go ", want: LanguageGo},
		{raw: "golang", want: LanguageGo},
		{raw: "", wantErr: true},
		{raw: "rust", wantErr: true},
	}

	for _, tt := range tests {
		got, err := ParseLanguage(tt.raw)
		if (err != nil) != tt.wantErr {
			t.Fatalf("ParseLanguage(%q) error = %v, wantErr %v", tt.raw, err, tt.wantErr)
		}
		if !tt.wantErr && got != tt.want {
			t.Fatalf("ParseLanguage(%q) = %q, want %q", tt.raw, got, tt.want)
		}
	}
}

func TestResolveYearDir(t *testing.T) {
	repoRoot := t.TempDir()
	challengePath := filepath.Join(repoRoot, "solutions", "challenge.py")
	if err := os.MkdirAll(filepath.Dir(challengePath), 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(challengePath, []byte("# marker"), 0644); err != nil {
		t.Fatalf("write marker: %v", err)
	}

	nested := filepath.Join(repoRoot, "cli", "internal")
	if err := os.MkdirAll(nested, 0755); err != nil {
		t.Fatalf("mkdir nested: %v", err)
	}

	got, err := ResolveYearDir(nested, 2018)
	if err != nil {
		t.Fatalf("ResolveYearDir failed: %v", err)
	}
	want := filepath.Join(repoRoot, "solutions", "2018")
	if got != want {
		t.Fatalf("ResolveYearDir = %q, want %q", got, want)
	}

	if _, err := ResolveYearDir(t.TempDir(), 2018); err == nil {
		t.Fatal("expected error when solutions/challenge.py is absent")
	}
}

func TestRunDayAndBulkSkipAndOverride(t *testing.T) {
	yearDir := t.TempDir()

	// Python single day (zero-padded day 5).
	if err := RunDay(2018, 5, Options{Language: LanguagePython, OutputDir: yearDir}); err != nil {
		t.Fatalf("RunDay python failed: %v", err)
	}

	pySol := filepath.Join(yearDir, "day05", "python", "day05.py")
	pyTest := filepath.Join(yearDir, "day05", "python", "tests", "day05_test.py")
	pyFixture := filepath.Join(yearDir, "day05", "python", "tests", "day05.test.txt")

	for _, p := range []string{pySol, pyTest, pyFixture} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("expected file %s: %v", p, err)
		}
	}

	solBytes, err := os.ReadFile(pySol)
	if err != nil {
		t.Fatalf("read %s: %v", pySol, err)
	}
	if !strings.Contains(string(solBytes), "class Day05(Challenge):") {
		t.Fatalf("unexpected python solution content:\n%s", string(solBytes))
	}

	// Modify solution file and verify default skip preserves it.
	if err := os.WriteFile(pySol, []byte("custom"), 0644); err != nil {
		t.Fatalf("write custom: %v", err)
	}
	if err := RunDay(2018, 5, Options{Language: LanguagePython, OutputDir: yearDir}); err != nil {
		t.Fatalf("RunDay skip failed: %v", err)
	}
	got, _ := os.ReadFile(pySol)
	if string(got) != "custom" {
		t.Fatalf("expected existing file to be skipped, got %q", string(got))
	}

	// OverrideExisting=true restores scaffolded content.
	if err := RunDay(2018, 5, Options{Language: LanguagePython, OutputDir: yearDir, OverrideExisting: true}); err != nil {
		t.Fatalf("RunDay override failed: %v", err)
	}
	got, _ = os.ReadFile(pySol)
	if !strings.Contains(string(got), "class Day05(Challenge):") {
		t.Fatalf("expected overridden python solution content, got %q", string(got))
	}

	// Go bulk scaffold and verify generated Go test compiles and passes.
	if err := RunBulk(2018, []int{18, 19}, Options{Language: LanguageGo, OutputDir: yearDir}); err != nil {
		t.Fatalf("RunBulk go failed: %v", err)
	}
	for _, day := range []string{"day18", "day19"} {
		for _, rel := range []string{
			filepath.Join(day, "go", day+".go"),
			filepath.Join(day, "go", day+"_test.go"),
			filepath.Join(day, "go", "tests", day+".test.txt"),
		} {
			if _, err := os.Stat(filepath.Join(yearDir, rel)); err != nil {
				t.Fatalf("expected go file %s: %v", rel, err)
			}
		}
	}

	goTestCmd := exec.Command("go", "test", "day18/go/day18.go", "day18/go/day18_test.go")
	goTestCmd.Dir = yearDir
	if out, err := goTestCmd.CombinedOutput(); err != nil {
		t.Fatalf("generated go test failed: %v\n%s", err, string(out))
	}
}
