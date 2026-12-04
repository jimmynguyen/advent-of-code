package initialize

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/template"

	"github.com/go-faster/errors"
)

// Language identifies the target solution language for scaffolding.
type Language string

const (
	LanguagePython Language = "python"
	LanguageGo     Language = "go"
)

// Options configures single-day and bulk solution folder scaffolding.
type Options struct {
	Language         Language
	OutputDir        string
	OverrideExisting bool
}

type templateData struct {
	Year      int
	Day       int
	PaddedDay string
}

type scaffoldFile struct {
	relPath  string
	template *template.Template
}

var (
	pythonSolutionTmpl = template.Must(template.New("pythonSolution").Parse(`# https://adventofcode.com/{{.Year}}/day/{{.Day}}
from typing import Any

from solutions.challenge import Challenge


class Day{{.PaddedDay}}(Challenge):
    def read_file(self, filename: str) -> Any:
        return super().read_file(filename)

    @staticmethod
    def solve_part1(parsed_input: Any) -> Any:
        raise NotImplementedError()

    @staticmethod
    def solve_part2(parsed_input: Any) -> Any:
        raise NotImplementedError()


if __name__ == "__main__":
    Day{{.PaddedDay}}().solve_all()
`))

	pythonTestTmpl = template.Must(template.New("pythonTest").Parse(`import os
import sys
import unittest

sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day{{.PaddedDay}}.python.day{{.PaddedDay}} import Day{{.PaddedDay}}


class TestDay{{.PaddedDay}}(unittest.TestCase):
    def test_part1(self):
        parsed_input = Day{{.PaddedDay}}().read_file(
            os.path.join(os.path.dirname(__file__), "day{{.PaddedDay}}.test.txt")
        )
        self.assertIsNone(Day{{.PaddedDay}}.solve_part1(parsed_input))

    # def test_part2(self):
    #     parsed_input = Day{{.PaddedDay}}().read_file(
    #         os.path.join(os.path.dirname(__file__), "day{{.PaddedDay}}.test.txt")
    #     )
    #     self.assertIsNone(Day{{.PaddedDay}}.solve_part2(parsed_input))


if __name__ == "__main__":
    unittest.main()
`))

	goSolutionTmpl = template.Must(template.New("goSolution").Parse(`// https://adventofcode.com/{{.Year}}/day/{{.Day}}
package main

import (
	"fmt"
	"os"
	"strings"
)

func readFile(filename string) []string {
	fileBytes, err := os.ReadFile(filename)
	if err != nil {
		panic(fmt.Sprintf("Failed to read file: %v", err))
	}
	return strings.Split(strings.TrimSpace(string(fileBytes)), "\n")
}

func part1(lines []string) int {
	return 0
}

func part2(lines []string) int {
	return 0
}

func main() {
	lines := readFile("../inputs/{{.Year}}/day{{.PaddedDay}}.txt")
	fmt.Println("{{.Year}} day{{.PaddedDay}} part 1 answer:", part1(lines))
	fmt.Println("{{.Year}} day{{.PaddedDay}} part 2 answer:", part2(lines))
}
`))

	goTestTmpl = template.Must(template.New("goTest").Parse(`package main

import "testing"

func TestPart1(t *testing.T) {
	lines := readFile("tests/day{{.PaddedDay}}.test.txt")

	expected := 0
	actual := part1(lines)
	if expected != actual {
		t.Fatalf("Expected %v but was %v", expected, actual)
	}
}

// func TestPart2(t *testing.T) {
// 	lines := readFile("tests/day{{.PaddedDay}}.test.txt")
//
// 	expected := 0
// 	actual := part2(lines)
// 	if expected != actual {
// 		t.Fatalf("Expected %v but was %v", expected, actual)
// 	}
// }
`))

	emptyFixtureTmpl = template.Must(template.New("emptyFixture").Parse(""))
)

// ParseLanguage normalizes a language flag value into a supported Language.
func ParseLanguage(raw string) (Language, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "python", "py":
		return LanguagePython, nil
	case "go", "golang":
		return LanguageGo, nil
	default:
		return "", errors.Errorf("unsupported language %q. Supported languages: python, go", raw)
	}
}

// ResolveYearDir locates the repository's solutions/ directory by walking upward from startDir
// for solutions/challenge.py, returning <repoRoot>/solutions/<year>.
func ResolveYearDir(startDir string, year int) (string, error) {
	dir := filepath.Clean(startDir)
	for {
		marker := filepath.Join(dir, "solutions", "challenge.py")
		if info, err := os.Stat(marker); err == nil && !info.IsDir() {
			return filepath.Join(dir, "solutions", strconv.Itoa(year)), nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.Errorf("could not locate solutions/challenge.py from %s; pass --output-dir (-o) explicitly", startDir)
		}
		dir = parent
	}
}

// RunDay scaffolds a solution folder for a single day.
func RunDay(year int, day int, opts Options) error {
	return RunBulk(year, []int{day}, opts)
}

// RunBulk scaffolds solution folders for all specified days.
func RunBulk(year int, daysList []int, opts Options) error {
	if len(daysList) == 0 {
		return errors.New("no days specified for initialization")
	}

	lang := opts.Language
	if lang == "" {
		lang = LanguagePython
	}

	yearDir := opts.OutputDir
	if yearDir == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return errors.Wrap(err, "failed to get current working directory")
		}
		resolved, err := ResolveYearDir(cwd, year)
		if err != nil {
			return err
		}
		yearDir = resolved
	}

	for _, day := range daysList {
		if err := scaffoldDay(yearDir, year, day, lang, opts.OverrideExisting); err != nil {
			return err
		}
	}

	return nil
}

func scaffoldDay(yearDir string, year int, day int, lang Language, overrideExisting bool) error {
	paddedDay := fmt.Sprintf("%02d", day)
	data := templateData{
		Year:      year,
		Day:       day,
		PaddedDay: paddedDay,
	}

	var files []scaffoldFile
	switch lang {
	case LanguagePython:
		files = []scaffoldFile{
			{
				relPath:  filepath.Join(fmt.Sprintf("day%s", paddedDay), "python", fmt.Sprintf("day%s.py", paddedDay)),
				template: pythonSolutionTmpl,
			},
			{
				relPath:  filepath.Join(fmt.Sprintf("day%s", paddedDay), "python", "tests", fmt.Sprintf("day%s_test.py", paddedDay)),
				template: pythonTestTmpl,
			},
			{
				relPath:  filepath.Join(fmt.Sprintf("day%s", paddedDay), "python", "tests", fmt.Sprintf("day%s.test.txt", paddedDay)),
				template: emptyFixtureTmpl,
			},
		}
	case LanguageGo:
		files = []scaffoldFile{
			{
				relPath:  filepath.Join(fmt.Sprintf("day%s", paddedDay), "go", fmt.Sprintf("day%s.go", paddedDay)),
				template: goSolutionTmpl,
			},
			{
				relPath:  filepath.Join(fmt.Sprintf("day%s", paddedDay), "go", fmt.Sprintf("day%s_test.go", paddedDay)),
				template: goTestTmpl,
			},
			{
				relPath:  filepath.Join(fmt.Sprintf("day%s", paddedDay), "go", "tests", fmt.Sprintf("day%s.test.txt", paddedDay)),
				template: emptyFixtureTmpl,
			},
		}
	default:
		return errors.Errorf("unsupported language %q", lang)
	}

	for _, f := range files {
		var buf bytes.Buffer
		if err := f.template.Execute(&buf, data); err != nil {
			return errors.Wrapf(err, "failed to render template for %s", f.relPath)
		}
		targetPath := filepath.Join(yearDir, f.relPath)
		if err := writeScaffoldFile(targetPath, buf.String(), overrideExisting); err != nil {
			return err
		}
	}

	return nil
}

func writeScaffoldFile(filePath string, content string, overrideExisting bool) error {
	if _, err := os.Stat(filePath); err == nil {
		if !overrideExisting {
			fmt.Printf("Skipping existing file: %s\n", filePath)
			return nil
		}
	} else if !os.IsNotExist(err) {
		return errors.Wrapf(err, "failed to check existing file: %s", filePath)
	}

	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return errors.Wrapf(err, "failed to create parent directory: %s", filePath)
	}

	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		return errors.Wrapf(err, "failed to write file: %s", filePath)
	}

	fmt.Printf("Created %s\n", filePath)
	return nil
}
