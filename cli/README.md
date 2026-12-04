# Advent of Code CLI (`aoc`)

A Go CLI (built with [Cobra](https://github.com/spf13/cobra) and [Viper](https://github.com/spf13/viper)) for automating Advent of Code workflows in this repository.

## What Is Currently Feasible

Right now, the CLI focuses on authenticated puzzle input retrieval, solution scaffolding, and standard CLI ergonomics:

- **Download Puzzle Inputs (`download` / `dl`)**
  - Fetches your personal puzzle input from `https://adventofcode.com/{year}/day/{day}/input` using your Advent of Code `session` cookie (`-s` / `--session` or `AOC_SESSION`).
  - Validates `--year` (`-y`) in `[2015, currentYear]` (defaults to the current year).
  - Supports **single-day mode** (`-d` / `--day` in `[1, 25]`, defaulting to the current day of the month during December, with `-p` / `--file-path`) and **bulk mode** (`--days` supporting comma-separated days/ranges like `18-25` or `1-10,12-25`, with `-o` / `--output-dir` writing `day{DD}.txt` files and `--delay` defaulting to `500ms` between HTTP requests).
  - Automatically creates missing parent directories when writing output files.
  - Skips existing files by default before issuing any HTTP request; pass `--override-existing` to overwrite existing files.
  - Trims leading/trailing whitespace (`strings.TrimSpace`) and writes the input with `0644` permissions.
  - Returns an error if validation fails or the server returns a non-`200` HTTP status.
- **Initialize Solution Folders (`initialize` / `init`)**
  - Scaffolds per-day solution folders under `solutions/{year}/day{DD}/{language}/` (auto-discovering `solutions/` from any subdirectory inside the repo, or overriding via `-o` / `--output-dir`).
  - Supports `--year` (`-y`), single `--day` (`-d`), bulk `--days`, and `--language` (`-l`, defaulting to `python`; supports `python`/`py` and `go`/`golang`).
  - **Python layout**: `day{DD}/python/day{DD}.py`, `day{DD}/python/tests/day{DD}_test.py`, and `day{DD}/python/tests/day{DD}.test.txt`.
  - **Go layout**: `day{DD}/go/day{DD}.go`, `day{DD}/go/day{DD}_test.go`, and `day{DD}/go/tests/day{DD}.test.txt`.
  - Skips existing files by default unless `--override-existing` is passed.
- **Fetch Puzzle Prompts (`prompt` / `p`)**
  - Fetches `https://adventofcode.com/{year}/day/{day}` (including Part 2 when authenticated via `-s` / `AOC_SESSION` and unlocked) and converts `<article class="day-desc">` to Markdown.
  - Prints to stdout by default, or saves to `-p` / `--file-path` (single-day) or `-o` / `--output-dir` (`--days`, writing `day{DD}.md` or `day{DD}.html` with `--raw`).
  - Supports `--part` (`0` = all unlocked, `1`, `2`), `--raw`, `--override-existing`, and `--delay` (default `500ms`).
  - > **AoC Copying Policy**: Avoid committing saved prompt files to public repositories; either read from stdout or save into a gitignored path / private submodule (such as `solutions/inputs/`).
- **Submit Answers (`submit` / `sub`)**
  - Posts answers to `https://adventofcode.com/{year}/day/{day}/answer` using `-p` / `--part` (`1` or `2`) and `-a` / `--answer` (or a positional argument).
  - Parses the response `<article>` message and reports whether the answer was accepted, incorrect (including too high/low hints), rate-limited (with cooldown), or already completed, exiting non-zero unless accepted.
- **Shell Autocompletion & Help (`completion`, `help`)**
  - Supports generating shell completion scripts for `bash`, `zsh`, `fish`, and `powershell` via Cobra's built-in `completion` command.

## Current Limitations & Caveats

- **Whitespace Trimming**: `strings.TrimSpace` is applied to downloaded inputs before saving, which removes trailing newlines (and any leading/trailing whitespace if a puzzle input relies on it).
- **No Retries**: Each non-skipped HTTP request runs once via `http.Client` with a `30s` timeout and `User-Agent: github.com/jimmynguyen/advent-of-code`.

## Build & Usage

### Prerequisites

- Go `1.26.0+` (see [`go.mod`](go.mod))
- Optional (for `make lint`): `staticcheck`

### Building

From the `cli/` directory:

```sh
# Install binary to ${HOME}/go/bin/aoc
make build

# Run clean, vet, lint, test, and build
make all
```

### Running

```sh
# Download a specific day's input
aoc download -s "<your_session_cookie>" -y 2026 -d 2 -p ../solutions/inputs/2026/day02.txt

# Using the 'dl' alias during December (defaults to current year and day)
aoc dl -s "<your_session_cookie>" -p ../solutions/inputs/2026/day02.txt

# Bulk download a range of days (skips existing files by default)
aoc download -s "<your_session_cookie>" -y 2018 --days 18-25 -o ../solutions/inputs/2018

# Bulk download using AOC_SESSION and overwrite existing files
AOC_SESSION="<your_session_cookie>" aoc download -y 2018 --days 1-10,12-25 -o ../solutions/inputs/2018 --override-existing

# Initialize a Python solution folder (default language is python)
aoc init -y 2018 -d 18

# Bulk initialize Go solution folders for days 18-25
aoc init -y 2018 --days 18-25 -l go

# Fetch a puzzle prompt as Markdown to stdout
aoc prompt -y 2018 -d 18

# Bulk save prompts (including unlocked Part 2) into the private inputs submodule
AOC_SESSION="<your_session_cookie>" aoc prompt -y 2018 --days 18-25 -o ../solutions/inputs/2018

# Submit an answer (via positional arg or -a/--answer)
AOC_SESSION="<your_session_cookie>" aoc submit -y 2018 -d 18 -p 1 12345
AOC_SESSION="<your_session_cookie>" aoc sub -y 2018 -d 18 -p 2 -a 67890

# Or run directly without installing
go run . download -s "<your_session_cookie>" -y 2018 --days 18-25 -o ../solutions/inputs/2018
```

## What Else Is Feasible to Add

Because the CLI already has Cobra + Viper wired up under `cmd/` and `internal/`, the following extensions are straightforward to support:

- **Config File Support**: Reading defaults (such as `session`) from a local `.aoc.yaml` config file via Viper.
- **Raw Whitespace Mode**: Optionally preserving raw whitespace (`--raw`) instead of applying `strings.TrimSpace`.
- **Future Puzzle Guard**: Guarding against requesting unreleased future puzzles before midnight EST.
