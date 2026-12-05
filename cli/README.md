# Advent of Code CLI (`aoc`)

A Go CLI (built with [Cobra](https://github.com/spf13/cobra) and [Viper](https://github.com/spf13/viper)) for automating Advent of Code workflows in this repository.

## What Is Currently Feasible

Right now, the CLI streamlines the full puzzle-solving loop inside the repository:

- **Context-Aware Defaults & Config File**
  - Automatically infers `--year` (`-y`) and `--day` (`-d`) from the current working directory when run inside `solutions/{year}/[day{DD}/...]`, falling back to the current year and December day.
  - Resolves `session` with precedence **`-s` / `--session` > `AOC_SESSION` env > config file**, checking `$AOC_CONFIG`, `<repo>/.aoc.yaml` (gitignored), `~/.config/aoc/config.yaml`, and `~/.aoc.yaml`:
    ```yaml
    session: "<your_session_cookie>"
    ```
- **Download Puzzle Inputs (`download` / `dl`)**
  - Fetches your personal puzzle input from `https://adventofcode.com/{year}/day/{day}/input`.
  - When run inside the repository, `-p` / `--file-path` defaults to `solutions/inputs/{year}/day{DD}.txt` and `-o` / `--output-dir` (with `--days`) defaults to `solutions/inputs/{year}/`.
  - Preserves leading indentation (e.g., ASCII grids/stacks) while trimming trailing `\r`/`\n` newlines, or preserves exact response bytes with `--raw`.
  - Skips existing files by default unless `--override-existing` is passed, creates missing parent directories, and sleeps `--delay` (default `500ms`) between HTTP requests in bulk mode.
- **Initialize Solution Folders (`initialize` / `init`)**
  - Scaffolds per-day solution folders under `solutions/{year}/day{DD}/{language}/` (`python` or `go`), with optional `--download` (plus `--delay`) to fetch `day{DD}.txt` into `solutions/inputs/{year}/` in the same step.
  - Skips existing files by default unless `--override-existing` is passed.
- **Fetch Puzzle Prompts (`prompt` / `p`)**
  - Fetches `https://adventofcode.com/{year}/day/{day}` (including Part 2 when authenticated and unlocked) and converts `<article class="day-desc">` to Markdown.
  - Prints to stdout by default, writes to `-p` / `-o`, or passes `--save` to write directly into `solutions/inputs/{year}/day{DD}.md` (or `.html` with `--raw`).
  - Supports `--part` (`0` = all unlocked, `1`, `2`), `--raw`, `--override-existing`, and `--delay` (default `500ms`).
  - > **AoC Copying Policy**: Avoid committing saved prompt files to public repositories; either read from stdout or save into a gitignored path / private submodule (such as `solutions/inputs/`).
- **Submit Answers (`submit` / `sub`)**
  - Posts answers to `https://adventofcode.com/{year}/day/{day}/answer` using `-p` / `--part` (`1` or `2`) and `-a` / `--answer` (or a positional argument).
  - Parses `<article>` feedback (accepted, incorrect with high/low hints, rate-limited, or already completed) and exits non-zero on rejected/unsolved submissions.
  - On accepted **`-p 1`**, automatically renders the newly unlocked **Part 2** Markdown to stdout. If Part 1 was already completed (with `--fetch-prompt`), prints Part 2 (when unlocked) or runs the completed-day prompt save/git step (when both parts are already done) and exits `0`; fails cleanly if `-p 2` is run before Part 1 is solved.
  - On accepted **`-p 2`** inside the repository, automatically saves the complete Part 1 + Part 2 `day{DD}.md` to `solutions/inputs/{year}/`, commits and pushes the day's files in `solutions/inputs/`, and prompts `[y/N]` before staging, committing (`feat: complete {year} day{DD} challenge`), and pushing `solutions/{year}/day{DD}/` + `solutions/inputs` in the parent repo (`--yes` auto-confirms; `--fetch-prompt=false` / `--git=false` disable the post-submit hooks).
- **Shell Autocompletion & Help (`completion`, `help`)**
  - Supports generating shell completion scripts for `bash`, `zsh`, `fish`, and `powershell` via Cobra's built-in `completion` command.

## Current Limitations & Caveats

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
# From solutions/2018/: initialize day18 and download its input into solutions/inputs/2018/day18.txt
aoc init -d 18 --download

# From solutions/2018/day18/python/: infer year=2018, day=18 from CWD
aoc prompt --part 1

# Submit Part 1 (prints Part 2 to stdout when accepted)
aoc submit -p 1 12345

# Submit Part 2 (saves full day18.md, commits/pushes inputs submodule, prompts before parent commit/push)
aoc submit -p 2 67890

# Explicit flags still work from any directory
aoc download -y 2026 -d 2 -p ../solutions/inputs/2026/day02.txt
aoc prompt -y 2018 --days 1-17 --save

# Or run directly without installing
go run . prompt -y 2018 -d 18
```

## What Else Is Feasible to Add

- **Future Puzzle Guard**: Guarding against requesting unreleased future puzzles before midnight EST.
- **Submission Caching / Answer Log**: Tracking local submissions to avoid accidentally re-submitting known wrong answers.
