# https://adventofcode.com/2018/day/18
from enum import StrEnum

import numpy as np
from scipy.signal import convolve2d

from solutions.challenge import Challenge


class CellState(StrEnum):
    OPEN_GROUND = "."
    TREES = "|"
    LUMBERYARD = "#"

CELL_STATE_TO_ID = {
    CellState.OPEN_GROUND: 0,
    CellState.TREES: 1,
    CellState.LUMBERYARD: 2
}
CELL_ID_TO_STATE = {cell_id: state.value for state, cell_id in CELL_STATE_TO_ID.items()}
NEIGHBOR_KERNEL = np.array([
    [1, 1, 1],
    [1, 0, 1],
    [1, 1, 1]
])

class Day18(Challenge):

    @staticmethod
    def draw_grid(grid: np.ndarray) -> None:
        for row in grid:
            print("".join(CELL_ID_TO_STATE[int(cell)] for cell in row))

    def read_file(self, filename: str) -> np.ndarray:
        lines = super().read_file(filename)
        nrows, ncols = len(lines), len(lines[0])
        grid = np.zeros((nrows, ncols), dtype=np.uint8)
        for row, line in enumerate(lines):
            for col, cell in enumerate(line):
                if cell == CellState.TREES:
                    grid[row, col] = CELL_STATE_TO_ID[CellState.TREES]
                elif cell == CellState.LUMBERYARD:
                    grid[row, col] = CELL_STATE_TO_ID[CellState.LUMBERYARD]
        return grid

    @staticmethod
    def _update_grid(
        grid: np.ndarray,
    ) -> None:
        open_ground_mask = grid == CELL_STATE_TO_ID[CellState.OPEN_GROUND]
        trees_mask = grid == CELL_STATE_TO_ID[CellState.TREES]
        lumberyard_mask = grid == CELL_STATE_TO_ID[CellState.LUMBERYARD]

        trees_neighbor_sum = convolve2d(trees_mask, NEIGHBOR_KERNEL, mode="same", boundary="fill", fillvalue=0)
        lumberyard_neighbor_sum = convolve2d(lumberyard_mask, NEIGHBOR_KERNEL, mode="same", boundary="fill", fillvalue=0)

        # An open acre will become filled with trees if three or more adjacent acres contained trees.
        # Otherwise, nothing happens.
        grid[open_ground_mask & (trees_neighbor_sum >= 3)] = CELL_STATE_TO_ID[CellState.TREES]

        # An acre filled with trees will become a lumberyard if three or more adjacent acres were lumberyards.
        # Otherwise, nothing happens.
        grid[trees_mask & (lumberyard_neighbor_sum >= 3)] = CELL_STATE_TO_ID[CellState.LUMBERYARD]

        # An acre containing a lumberyard will remain a lumberyard if it was adjacent to at least one other
        # lumberyard and at least one acre containing trees. Otherwise, it becomes open.
        grid[lumberyard_mask & ~((lumberyard_neighbor_sum >= 1) & (trees_neighbor_sum >= 1))] = CELL_STATE_TO_ID[CellState.OPEN_GROUND]

    @staticmethod
    def _compute_resource_value(
        grid: np.ndarray
    ) -> int:
        num_trees = np.sum(grid == CELL_STATE_TO_ID[CellState.TREES])
        num_lumberyards = np.sum(grid == CELL_STATE_TO_ID[CellState.LUMBERYARD])
        return num_trees * num_lumberyards

    @staticmethod
    def _solve_naive(
        grid: np.ndarray,
        max_steps: int = 10,
        debug: bool = False,
    ) -> None:
        if debug:
            print("Initial state:")
            Day18.draw_grid(grid)
        for step in range(max_steps):
            Day18._update_grid(grid)
            if debug:
                print(f"After {step + 1} minute(s):")
                Day18.draw_grid(grid)

        return Day18._compute_resource_value(grid)

    @staticmethod
    def _solve_optimized(
        grid: np.ndarray,
        max_steps: int = 10,
    ) -> int:
        seen: dict[bytes, int] = {}
        for step in range(max_steps):
            grid_bytes = grid.tobytes()
            if grid_bytes not in seen:
                seen[grid_bytes] = step
            else:
                cycle_start = seen[grid_bytes]
                cycle_len = step - cycle_start
                target_step = cycle_start + (max_steps - cycle_start) % cycle_len
                target_grid_bytes = next((k for k, v in seen.items() if v == target_step), None)
                if target_grid_bytes is None:
                    raise ValueError("Target grid not found in seen states.")
                grid = np.frombuffer(target_grid_bytes, dtype=np.uint8)
                break

            Day18._update_grid(grid)

        return Day18._compute_resource_value(grid)

    @staticmethod
    def solve_part1(
        grid: np.ndarray,
        max_steps: int = 10,
        debug: bool = False,
        soln_version: str = "optimized"
    ) -> int:
        grid = grid.copy()
        if soln_version == "naive":
            return Day18._solve_naive(grid, max_steps=max_steps, debug=debug)
        elif soln_version == "optimized":
            return Day18._solve_optimized(grid, max_steps=max_steps)
        else:
            raise ValueError(f"Invalid solution version: {soln_version}")

    @staticmethod
    def solve_part2(grid: np.ndarray) -> int:
        return Day18.solve_part1(grid, max_steps=1000000000)


if __name__ == "__main__":
    Day18().solve_all()
