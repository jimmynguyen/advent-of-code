package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/go-faster/errors"
	"github.com/jimmynguyen/advent-of-code/cli/internal/days"
)

// FindRepoRoot locates the repository root by walking upward from startDir
// until solutions/challenge.py is found.
func FindRepoRoot(startDir string) (string, error) {
	dir := filepath.Clean(startDir)
	for {
		marker := filepath.Join(dir, "solutions", "challenge.py")
		if info, err := os.Stat(marker); err == nil && !info.IsDir() {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.Errorf("could not locate solutions/challenge.py from %s", startDir)
		}
		dir = parent
	}
}

// InferYearDay inspects startDir relative to the repository root and returns any
// valid Advent of Code year and day encoded in solutions/<year>[/day<DD>].
func InferYearDay(startDir string) (int, int) {
	repoRoot, err := FindRepoRoot(startDir)
	if err != nil {
		return 0, 0
	}

	rel, err := filepath.Rel(repoRoot, filepath.Clean(startDir))
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return 0, 0
	}

	parts := strings.Split(rel, string(filepath.Separator))
	if len(parts) < 2 || parts[0] != "solutions" {
		return 0, 0
	}

	year, err := strconv.Atoi(parts[1])
	if err != nil || days.ValidateYear(year) != nil {
		return 0, 0
	}

	if len(parts) >= 3 && strings.HasPrefix(parts[2], "day") {
		dayStr := strings.TrimPrefix(parts[2], "day")
		if day, err := strconv.Atoi(dayStr); err == nil && days.ValidateDay(day) == nil {
			return year, day
		}
	}

	return year, 0
}

// SolutionYearDir returns <repoRoot>/solutions/<year>.
func SolutionYearDir(repoRoot string, year int) string {
	return filepath.Join(repoRoot, "solutions", strconv.Itoa(year))
}

// SolutionDayRelPath returns solutions/<year>/day<DD> using forward slashes for git.
func SolutionDayRelPath(year, day int) string {
	return fmt.Sprintf("solutions/%d/day%02d", year, day)
}

// InputsDir returns <repoRoot>/solutions/inputs.
func InputsDir(repoRoot string) string {
	return filepath.Join(repoRoot, "solutions", "inputs")
}

// InputYearDir returns <repoRoot>/solutions/inputs/<year>.
func InputYearDir(repoRoot string, year int) string {
	return filepath.Join(InputsDir(repoRoot), strconv.Itoa(year))
}

// InputFilePath returns <repoRoot>/solutions/inputs/<year>/day<DD>.txt.
func InputFilePath(repoRoot string, year, day int) string {
	return filepath.Join(InputYearDir(repoRoot, year), fmt.Sprintf("day%02d.txt", day))
}

// PromptFilePath returns <repoRoot>/solutions/inputs/<year>/day<DD>.md (or .html when raw is true).
func PromptFilePath(repoRoot string, year, day int, raw bool) string {
	ext := "md"
	if raw {
		ext = "html"
	}
	return filepath.Join(InputYearDir(repoRoot, year), fmt.Sprintf("day%02d.%s", day, ext))
}
