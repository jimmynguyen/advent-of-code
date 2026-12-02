# Advent of Code CLI (`aoc`)

A Go CLI (built with [Cobra](https://github.com/spf13/cobra) and [Viper](https://github.com/spf13/viper)) for automating Advent of Code workflows in this repository.

## What Is Currently Feasible

Right now, the CLI focuses on authenticated puzzle input retrieval and standard CLI ergonomics:

- **Download Puzzle Inputs (`download` / `dl`)**
  - Fetches your personal puzzle input from `https://adventofcode.com/{year}/day/{day}/input` using your Advent of Code `session` cookie.
  - Validates `--year` (`-y`) in `[2015, currentYear]` (defaults to the current year).
  - Validates `--day` (`-d`) in `[1, 25]` (defaults to the current day of the month during December, or `0` outside December so `--day` must be provided explicitly).
  - Trims leading/trailing whitespace (`strings.TrimSpace`) and writes the input to `--file-path` (`-p`) with `0644` permissions.
  - Returns an error if validation fails or the server returns a non-`200` HTTP status.
- **Shell Autocompletion & Help (`completion`, `help`)**
  - Supports generating shell completion scripts for `bash`, `zsh`, `fish`, and `powershell` via Cobra's built-in `completion` command.

## Current Limitations & Caveats

- **Required Flags vs. Environment Variables**: Although Viper is configured with the `AOC_` environment prefix (`AOC_SESSION`, etc.), `--session` (`-s`) and `--file-path` (`-p`) are marked required at the Cobra flag layer (`MarkPersistentFlagRequired` / `MarkFlagRequired`). As a result, `-s` / `--session` must still be passed on the command line rather than relying solely on `AOC_SESSION`.
- **Parent Directories Must Exist**: `download` writes directly to `--file-path` via `os.WriteFile` and does not create missing parent directories.
- **Whitespace Trimming**: `strings.TrimSpace` is applied to the downloaded body before saving, which removes trailing newlines (and any leading/trailing whitespace if a puzzle input relies on it).
- **No Caching, Retries, or Custom `User-Agent`**: Each run issues a single HTTP `GET` request via `http.Client` without checking whether the output file already exists or setting an Advent of Code automation `User-Agent` header.

## Build & Usage

### Prerequisites

- Go `1.23.3+` (see [`go.mod`](go.mod))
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

# Or run directly without installing
go run . download -s "<your_session_cookie>" -y 2026 -d 2 -p ../solutions/inputs/2026/day02.txt
```

## What Else Is Feasible to Add

Because the CLI already has Cobra + Viper wired up under `cmd/` and `internal/`, the following extensions are straightforward to support:

- **True Environment Variable / Config File Support**: Moving required checks (`session`, `file-path`) into `PreRunE` / `RunE` via Viper so `AOC_SESSION` (or a config file) works without passing `-s` on every invocation.
- **Safer File Handling & Caching**: Calling `os.MkdirAll` for parent directories, adding an `--overwrite` / `--force` flag (skipping download if the file already exists), and optionally preserving raw whitespace (`--raw`).
- **Answer Submission (`submit`)**: Posting answers to `https://adventofcode.com/{year}/day/{day}/answer` (`level=1|2`, `answer=...`) and reporting whether the answer was accepted, incorrect (too high/low), or rate-limited.
- **Puzzle Prompt Fetching**: Downloading `https://adventofcode.com/{year}/day/{day}` (authenticated so Part 2 is included once unlocked) and rendering or saving the problem statement.
- **Solution Scaffolding (`new` / `init`)**: Generating boilerplate solution files under `solutions/{year}/day{day}.py` alongside downloading the matching input file.
- **AoC Automation Etiquette**: Setting a descriptive `User-Agent` header (per Advent of Code's automation guidelines) and guarding against downloading unreleased future puzzles before midnight EST.
