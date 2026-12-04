# Solutions to Advent of Code Challenges

https://adventofcode.com/

## Structure

```text
solutions/
├── challenge.py         # Base Challenge class shared by Python solutions
├── inputs/              # Git submodule with personal puzzle inputs (see inputs/README.md)
└── {year}/              # Per-year puzzle solutions grouped by day and language
    └── day{DD}/
        ├── python/
        │   ├── day{DD}.py
        │   └── tests/
        │       ├── day{DD}_test.py
        │       └── day{DD}.test.txt
        └── go/
            ├── day{DD}.go
            ├── day{DD}_test.go
            └── tests/
                └── day{DD}.test.txt
```

### Layout Conventions

- **Python (`{year}/day{DD}/python/`)**:
  - Solutions: `solutions/{year}/day{DD}/python/day{DD}.py`
  - Unit tests & sample fixtures: `solutions/{year}/day{DD}/python/tests/day{DD}_test.py` and `day{DD}.test*.txt`
- **Go (`{year}/day{DD}/go/`)**:
  - Solutions: `solutions/{year}/day{DD}/go/day{DD}.go` (reads `../inputs/{year}/day{DD}.txt` relative to `solutions/{year}/`)
  - Unit tests & sample fixtures: `solutions/{year}/day{DD}/go/day{DD}_test.go` and `tests/day{DD}.test.txt`

### Shared Base Class (`challenge.py`)

Python solutions subclass [`Challenge`](challenge.py) and implement `solve_part1` and `solve_part2`. Calling `Day{DD}().solve_all()`:

1. Infers the year from the concrete `Day{DD}` class file path (falling back to the current working directory).
2. Infers the day name from the lowercase class name (e.g., `Day01` -> `day01`).
3. Loads `solutions/inputs/{year}/{classname}.txt` and prints both part 1 and part 2 answers.

## Setup & Running

Make sure the Conda environment (`advent-of-code`), editable package (`pip install -e . --no-build-isolation`), and `solutions/inputs/` submodule are set up as described in the [root README](../README.md).

### Run a Single Solution

```sh
# Python solution (from repo root or solutions/{year}/, no PYTHONPATH needed)
python solutions/2026/day01/python/day01.py

# Or from solutions/{year}/:
cd solutions/2026
python day01/python/day01.py

# Go solution (from solutions/{year}/)
cd solutions/2018
go run day01/go/day01.go
```

### Run All Solutions for a Year

```sh
cd solutions/2026
../../run_all.sh
```

### Run Unit Tests

```sh
# Python (single day or full year, from repo root or solutions/{year}/)
python -m unittest solutions/2026/day01/python/tests/day01_test.py
python -m unittest solutions/2026/day*/python/tests/*_test.py

# Go (from solutions/{year}/)
cd solutions/2018
go test day04/go/day04.go day04/go/day04_test.go
```
