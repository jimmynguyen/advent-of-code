# https://adventofcode.com/2017/day/22
from collections import defaultdict

import numpy as np
from numba import njit
from solutions.challenge import Challenge

_CLEAN = 0
_WEAKENED = 1
_INFECTED = 2
_FLAGGED = 3

_STATE_TO_INT = {".": _CLEAN, "W": _WEAKENED, "#": _INFECTED, "F": _FLAGGED}


@njit
def _bursts_kernel(
    grid: np.ndarray,
    y: int,
    x: int,
    direction: int,
    remaining: int,
    part2: bool,
) -> tuple[int, int, int, int, int]:
    dy = (-1, 0, 1, 0)
    dx = (0, 1, 0, -1)
    height, width = grid.shape
    infections = 0

    while remaining > 0:
        if y < 0 or y >= height or x < 0 or x >= width:
            return infections, y, x, direction, remaining

        state = grid[y, x]
        if state == _CLEAN:
            direction = (direction + 3) & 3
        elif state == _INFECTED:
            direction = (direction + 1) & 3
        elif state == _FLAGGED:
            direction = (direction + 2) & 3

        if part2:
            state = (state + 1) & 3
        else:
            state = _INFECTED if state == _CLEAN else _CLEAN

        grid[y, x] = state
        if state == _INFECTED:
            infections += 1

        y += dy[direction]
        x += dx[direction]
        remaining -= 1

    return infections, y, x, direction, 0


def turn(
    node: str,
    dir: str,
):
    match node:
        case "#":
            match dir:
                case "^":
                    return ">"
                case ">":
                    return "v"
                case "v":
                    return "<"
                case "<":
                    return "^"
                case _:
                    raise Exception(f"Found unexpected dir={dir}")
        case ".":
            match dir:
                case "^":
                    return "<"
                case "<":
                    return "v"
                case "v":
                    return ">"
                case ">":
                    return "^"
                case _:
                    raise Exception(f"Found unexpected dir={dir}")
        case "W":
            return dir
        case "F":
            match dir:
                case "^":
                    return "v"
                case "v":
                    return "^"
                case "<":
                    return ">"
                case ">":
                    return "<"
                case _:
                    raise Exception(f"Found unexpected dir={dir}")
        case _:
            raise Exception(f"Found unexpected node={node}")


def draw_grid(
    grid: dict[tuple[int,int],str],
):
    x_min = min(x for _, x in grid.keys())
    x_max = max(x for _, x in grid.keys())
    y_min = min(y for y, _ in grid.keys())
    y_max = max(y for y, _ in grid.keys())
    print("\n".join("".join(grid[(y, x)] for x in range(x_min, x_max + 1)) for y in range(y_min, y_max + 1)) + "\n")


class Day22(Challenge):
    def read_file(self, filename: str) -> tuple[dict[tuple[int,int],str],int]:
        lines = super().read_file(filename)
        grid = defaultdict(lambda: ".")
        for y, line in enumerate(lines):
            for x, character in enumerate(line):
                grid[(y, x)] = character
        return grid, len(lines)


    @staticmethod
    def _solve_naive(
        parsed_input: tuple[dict[tuple[int,int],str],int],
        num_iterations: int = 10000,
        part2: bool = False,
        verbose: bool = False,
    ) -> int:
        grid, grid_size = parsed_input
        if verbose:
            draw_grid(grid)
        pos = (grid_size // 2, grid_size // 2)
        dir = "^"
        infection_count = 0
        for _ in range(num_iterations):
            dir = turn(grid[pos], dir)
            grid[pos] = {".": "#", "#": "."}[grid[pos]] if not part2 else {".": "W", "W": "#", "#": "F", "F": "."}[grid[pos]]
            infection_count += 1 if grid[pos] == "#" else 0
            pos = (pos[0] + defaultdict(lambda: 0, {"^": -1, "v": 1})[dir], pos[1] + defaultdict(lambda: 0, {">": 1, "<": -1})[dir])
            if verbose:
                draw_grid(grid)
        return infection_count


    @staticmethod
    def solve(
        parsed_input: tuple[dict[tuple[int,int],str],int],
        num_iterations: int = 10000,
        part2: bool = False,
        verbose: bool = False,
        soln_version: str = "optimized",
    ) -> int:
        if verbose:
            return Day22._solve_naive(parsed_input, num_iterations=num_iterations, part2=part2, verbose=True)

        match soln_version:
            case "naive":
                return Day22._solve_naive(parsed_input, num_iterations=num_iterations, part2=part2, verbose=False)
            case "optimized":
                grid, grid_size = parsed_input
                pad = min(1024, max(64, num_iterations))
                size = grid_size + 2 * pad
                grid_arr = np.zeros((size, size), dtype=np.int8)
                for (gy, gx), ch in grid.items():
                    if ch != ".":
                        grid_arr[gy + pad, gx + pad] = _STATE_TO_INT[ch]

                y = grid_size // 2 + pad
                x = grid_size // 2 + pad
                direction = 0
                remaining = num_iterations
                total_infections = 0

                while remaining > 0:
                    infections, y, x, direction, remaining = _bursts_kernel(
                        grid_arr, y, x, direction, remaining, part2
                    )
                    total_infections += int(infections)
                    if remaining > 0:
                        old_h, old_w = grid_arr.shape
                        extra_y = old_h // 2 + 1
                        extra_x = old_w // 2 + 1
                        expanded = np.zeros((old_h + 2 * extra_y, old_w + 2 * extra_x), dtype=np.int8)
                        expanded[extra_y:extra_y + old_h, extra_x:extra_x + old_w] = grid_arr
                        grid_arr = expanded
                        y += extra_y
                        x += extra_x

                return total_infections
            case _:
                raise ValueError(f"Unsupported soln_version={soln_version}")


    @staticmethod
    def solve_part1(
        parsed_input: tuple[dict[tuple[int,int],str],int],
        num_iterations: int = 10000,
        soln_version: str = "optimized",
    ) -> int:
        return Day22.solve(parsed_input, num_iterations=num_iterations, soln_version=soln_version)


    @staticmethod
    def solve_part2(
        parsed_input: tuple[dict[tuple[int,int],str],int],
        num_iterations: int = 10000000,
        soln_version: str = "optimized",
    ) -> int:
        return Day22.solve(parsed_input, num_iterations=num_iterations, part2=True, soln_version=soln_version)


if __name__ == "__main__":
    Day22().solve_all()
