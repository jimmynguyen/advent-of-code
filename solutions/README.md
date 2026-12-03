# Solutions to Advent of Code Challenges

https://adventofcode.com/

## Structure

```text
solutions/
├── challenge.py         # Base Challenge class shared by Python solutions
├── inputs/              # Git submodule with personal puzzle inputs (see inputs/README.md)
├── 2015/ ... 2017/      # Single-file Python solutions (day{DD}.py) + tests/
├── 2018/                # Go solutions (day{DD}/day{DD}.go)
├── 2020/ ... 2024/      # Single-file Python solutions (day{DD}.py) + tests/
└── 2025/ ... 2026/      # Per-day Python directories (day{DD}/day{DD}.py) + day{DD}/tests/
```

### Layout Conventions by Year

- **Flat Python layout (`2015`–`2017`, `2020`–`2024`)**:
  - Solutions: `solutions/{year}/day{DD}.py`
  - Unit tests & sample fixtures: `solutions/{year}/tests/test_day{DD}.py` and `test_day{DD}.*.txt`
- **Per-day Python layout (`2025`–`2026`)**:
  - Solutions: `solutions/{year}/day{DD}/day{DD}.py`
  - Unit tests & sample fixtures: `solutions/{year}/day{DD}/tests/day{DD}_test.py` and `day{DD}.test.txt`
- **Go layout (`2018`)**:
  - Solutions: `solutions/2018/day{DD}/day{DD}.go` (reads `../inputs/2018/day{DD}.txt` relative to `solutions/2018/`)

### Shared Base Class (`challenge.py`)

Python solutions subclass [`Challenge`](challenge.py) and implement `solve_part1` and `solve_part2`. Calling `Day{DD}().solve_all()`:

1. Infers the year from the current working directory (`os.path.basename(os.getcwd())`).
2. Infers the day name from the lowercase class name (e.g., `Day01` -> `day01`).
3. Loads `solutions/inputs/{year}/{classname}.txt` and prints both part 1 and part 2 answers.

## Setup & Running

Make sure the Conda environment (`advent-of-code`) and `solutions/inputs/` submodule are set up as described in the [root README](../README.md).

Because `Challenge.solve_all()`, Go relative input paths, and unit test fixture paths all assume `solutions/{year}/` as the working directory—and Python solutions import `solutions.challenge` from the repo root—run commands from inside the target year directory with `PYTHONPATH=../..`:

### Run a Single Solution

```sh
# Flat Python layout (e.g., 2024)
cd solutions/2024
PYTHONPATH=../.. python day01.py

# Per-day Python layout (e.g., 2026)
cd solutions/2026
PYTHONPATH=../.. python day01/day01.py

# Go solution (2018)
cd solutions/2018
go run day01/day01.go
```

### Run All Solutions for a Year

```sh
cd solutions/2024
../../run_all.sh
```

### Run Unit Tests

From inside `solutions/{year}/`:

```sh
# Flat Python layout (single day or full year)
PYTHONPATH=../.. python -m unittest tests/test_day01.py
PYTHONPATH=../.. python -m unittest discover -s tests

# Per-day Python layout
PYTHONPATH=../.. python -m unittest day01/tests/day01_test.py
```
