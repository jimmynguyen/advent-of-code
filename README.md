# Advent of Code Solutions and Tools

https://adventofcode.com/

## Repository Structure

```text
.
├── cli/                 # Go CLI (aoc) for inputs, prompts, solution scaffolding, and answer submission (see cli/README.md)
├── solutions/           # Yearly puzzle solutions in Python and Go, plus tests (see solutions/README.md)
│   ├── challenge.py     # Shared Python base class for input loading & running parts 1 and 2
│   └── inputs/          # Private git submodule storing personal puzzle inputs & prompts per year (see solutions/inputs/README.md)
├── .gitmodules          # Submodule configuration for solutions/inputs
├── environment.yml      # Conda environment specification (advent-of-code, Python 3.12)
└── run_all.sh           # Runner script for executing solutions across all years or a single year
```

## Repository Setup

### 1. Clone Repository & Submodules

Puzzle inputs and prompts live in a separate repository (`git@github.com:jimmynguyen/advent-of-code-inputs.git`, configured in [`.gitmodules`](.gitmodules)) mounted at `solutions/inputs/`:

```sh
git clone --recurse-submodules <repo-url>
```

If you already cloned without `--recurse-submodules`:

```sh
git submodule update --init --recursive
```

> **Note:** Cloning `solutions/inputs` requires SSH access to `git@github.com:jimmynguyen/advent-of-code-inputs.git`. If you do not have access, you can create `solutions/inputs/{year}/` locally and populate `day{DD}.txt` / `day{DD}.md` files with your own inputs and prompts using the `aoc` CLI.

### 2. Set Up the Python Environment

Create and activate the Conda environment defined in [`environment.yml`](environment.yml), then install the repository in editable mode so `solutions` is importable without `PYTHONPATH`:

```sh
conda env create -f environment.yml
conda activate advent-of-code
pip install -e . --no-build-isolation
```

### 3. Build the Go CLI (Optional)

Go `1.23.3+` is required for [`cli/`](cli/README.md) and the Go solutions in [`solutions/2018/`](solutions/2018). To install the `aoc` binary to `${HOME}/go/bin/aoc`:

```sh
cd cli
make build
```

See [`cli/README.md`](cli/README.md) for CLI capabilities, flags, and usage examples.

## Running Solutions

With the editable package installed, Python solutions resolve `solutions.challenge` and `solutions/inputs/{year}/day{DD}.txt` automatically without setting `PYTHONPATH`. Go solutions expect the working directory to be `solutions/{year}/` so relative input paths (`../inputs/{year}/day{DD}.txt`) resolve cleanly.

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
