# Advent of Code Solutions and Tools

https://adventofcode.com/

## Repository Structure

```text
.
├── cli/                 # Go CLI (aoc) for downloading puzzle inputs (see cli/README.md)
├── solutions/           # Yearly puzzle solutions in Python and Go, plus tests (see solutions/README.md)
│   ├── challenge.py     # Shared Python base class for input loading & running parts 1 and 2
│   └── inputs/          # Git submodule storing personal puzzle inputs per year (see solutions/inputs/README.md)
├── .gitmodules          # Submodule configuration for solutions/inputs
├── environment.yml      # Conda environment specification (advent-of-code, Python 3.12)
└── run_all.sh           # Runner script for executing solutions across all years or a single year
```

## Repository Setup

### 1. Clone Repository & Submodules

Puzzle inputs live in a separate repository (`git@github.com:jimmynguyen/advent-of-code-inputs.git`, configured in [`.gitmodules`](.gitmodules)) mounted at `solutions/inputs/`:

```sh
git clone --recurse-submodules <repo-url>
```

If you already cloned without `--recurse-submodules`:

```sh
git submodule update --init --recursive
```

> **Note:** Cloning `solutions/inputs` requires SSH access to `git@github.com:jimmynguyen/advent-of-code-inputs.git`. If you do not have access, you can create `solutions/inputs/{year}/` locally and populate `day{DD}.txt` files with your own inputs using the `aoc` CLI.

### 2. Set Up the Python Environment

Create and activate the Conda environment defined in [`environment.yml`](environment.yml):

```sh
conda env create -f environment.yml
conda activate advent-of-code
```

### 3. Build the Go CLI (Optional)

Go `1.23.3+` is required for [`cli/`](cli/README.md) and the Go solutions in [`solutions/2018/`](solutions/2018). To install the `aoc` binary to `${HOME}/go/bin/aoc`:

```sh
cd cli
make build
```

See [`cli/README.md`](cli/README.md) for CLI capabilities, flags, and usage examples.

## Running Solutions

Python solutions rely on `PYTHONPATH` including the repository root (so `from solutions.challenge import Challenge` resolves) and expect the current working directory to be `solutions/{year}/` (so `Challenge.solve_all()` detects the year and resolves `solutions/inputs/{year}/day{DD}.txt`).

- **Run all solutions across all years** (from the repository root):

  ```sh
  ./run_all.sh
  ```

- **Run all solutions for a single year** (from `solutions/{year}/`):

  ```sh
  cd solutions/2024
  ../../run_all.sh
  ```

- **Run an individual day or its tests**: See [`solutions/README.md`](solutions/README.md).
