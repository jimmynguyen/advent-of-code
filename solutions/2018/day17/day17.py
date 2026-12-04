# https://adventofcode.com/2018/day/17
from typing import Union

from solutions.challenge import Challenge
from collections import defaultdict


ParsedChallengeInput = tuple[dict[tuple[int,int],str],set[tuple[int,int]]]


CLAY = "#"
SAND = "."
WATER_SPRING = "+"
WATER_SETTLED = "~"
WATER_FLOWING = "|"
COORDS_WATER_SPRING = (0, 500)


def draw_grid(
    grid: dict[tuple[int,int],str],
    iteration: Union[int|None] = None,
    coords_water: Union[list[tuple[int,int]], None] = None,
):
    ymin = min(y for y, _ in grid.keys())
    ymax = max(y for y, _ in grid.keys()) + 1
    xmin = min(x for _, x in grid.keys()) - 1
    xmax = max(x for _, x in grid.keys()) + 2
    grid_str = ""
    for y in range(ymin, ymax):
        for x in range(xmin, xmax):
            if coords_water is not None and (y, x) in coords_water:
                grid_str += "W"
            else:
                grid_str += grid[(y, x)]
        grid_str += "\n"
    if iteration is not None:
        print(f"iteration: {iteration}")
    print(grid_str)


class Day17(Challenge):
    @staticmethod
    def assert_grid_in_sync(
        grid: dict[tuple[int, int], str],
        blocked_coords: set[tuple[int, int]],
    ) -> None:
        grid_blocked_coords = {
            coords
            for coords, tile in grid.items()
            if tile in (CLAY, WATER_SETTLED, WATER_FLOWING)
        }
        assert grid_blocked_coords == blocked_coords, (
            f"Grid and blocked_coords differ: "
            f"missing from grid={blocked_coords - grid_blocked_coords}, "
            f"unexpected in grid={grid_blocked_coords - blocked_coords}"
        )

    def read_file(self, filename) -> ParsedChallengeInput:
        lines = super().read_file(filename)
        grid = defaultdict(lambda: SAND)
        grid[COORDS_WATER_SPRING] = WATER_SPRING # initialize spring of water at x=500, y=0
        blocked_coords = set()
        for line in lines:
            axis1, axis2 = tuple(line.split(", "))
            axis1_value = int(axis1.split("=")[1])
            axis2_start, axis2_end = tuple(int(x) for x in axis2.split("=")[1].split(".."))
            if axis1.startswith("x"):
                x = axis1_value
                for y in range(axis2_start, axis2_end + 1):
                    coords = (y, x)
                    grid[coords] = CLAY
                    blocked_coords.add(coords)
            elif axis1.startswith("y"):
                y = axis1_value
                for x in range(axis2_start, axis2_end + 1):
                    coords = (y, x)
                    grid[coords] = CLAY
                    blocked_coords.add(coords)
            else:
                raise ValueError(f"Invalid axis: {axis1[0]}")
        return grid, blocked_coords


    @staticmethod
    def solve_part1(
        parsed_input: ParsedChallengeInput,
        verbose: bool = False,
        max_iterations: int = 1_000_000_000,
        debug: bool = False,
        target_tile_types: list[str] = [WATER_FLOWING, WATER_SETTLED],
    ):
        # blocked_coords tracks water for counting; only clay and settled water support it.
        grid, blocked_coords = parsed_input
        solid_coords = set(blocked_coords)
        solid_by_row = defaultdict(set)
        solid_by_column = defaultdict(set)
        for y, x in solid_coords:
            solid_by_row[y].add(x)
            solid_by_column[x].add(y)
        min_y = min(y for y, _ in blocked_coords)
        max_y = max(y for y, _ in blocked_coords)
        iteration = -1
        coords_water = [COORDS_WATER_SPRING]
        while coords_water:
            iteration += 1
            if iteration > max_iterations:
                raise RuntimeError(f"Exceeded max_iterations={max_iterations}")
            if debug and iteration % (max_iterations // 10_000) == 0:
                print(f"iteration={iteration}, coords_water={len(coords_water)}")
            if verbose:
                draw_grid(grid, iteration, coords_water)
            if debug:
                Day17.assert_grid_in_sync(grid, blocked_coords)
            y_water, x_water = coords_water.pop()
            y_clay = min(
                (y for y in solid_by_column[x_water] if y > y_water),
                default=None,
            )
            if y_clay is None:
                blocked_coords.update((y, x_water) for y in range(y_water, max_y + 1))
                for y in range(y_water, max_y + 1):
                    grid[(y, x_water)] = WATER_FLOWING
                continue
            blocked_coords.update((y, x_water) for y in range(y_water, y_clay))
            for y in range(y_water, y_clay):
                grid[(y, x_water)] = WATER_FLOWING

            y_water = y_clay - 1
            row_xs = solid_by_row[y_water]
            x_clay_start = max((x for x in row_xs if x < x_water), default=None)
            x_clay_end = min((x for x in row_xs if x > x_water), default=None)

            if x_clay_start is None:
                x_hole_start = x_water - 1
                while (y_clay, x_hole_start) in solid_coords and x_hole_start > 0: x_hole_start -= 1
                x_clay_start = x_hole_start - 1
            if x_clay_end is None:
                x_hole_end = x_water + 1
                while (y_clay, x_hole_end) in solid_coords: x_hole_end += 1
                x_clay_end = x_hole_end + 1

            floor_xs = solid_by_row[y_clay]
            x_hole_start = next(
                (x for x in range(x_water - 1, x_clay_start, -1) if x not in floor_xs),
                x_clay_start,
            )
            x_hole_end = next(
                (x for x in range(x_water + 1, x_clay_end) if x not in floor_xs),
                x_clay_end,
            )
            if x_hole_start != x_clay_start or x_hole_end != x_clay_end:
                if x_hole_start not in row_xs and x_hole_start not in floor_xs:
                    coords_water.append((y_water, x_hole_start))
                    blocked_coords.add((y_water, x_hole_start))
                    grid[(y_water, x_hole_start)] = WATER_FLOWING
                for x in range(x_hole_start + 1, x_hole_end + 1):
                    if x not in row_xs and x not in floor_xs:
                        coords_water.append((y_water, x))
                for x in range(x_hole_start + 1, x_hole_end + 1):
                    if x not in row_xs:
                        blocked_coords.add((y_water, x))
                        grid[(y_water, x)] = WATER_FLOWING
            else:
                blocked_coords.update((y_water, x) for x in range(x_clay_start + 1, x_clay_end))
                for x in range(x_clay_start + 1, x_clay_end):
                    grid[(y_water, x)] = WATER_SETTLED
                    solid_coords.add((y_water, x))
                    solid_by_row[y_water].add(x)
                    solid_by_column[x].add(y_water)

                coords_water.append((y_water - 1, x_water))

        return sum(
            min_y <= y <= max_y and tile in target_tile_types
            for (y, _), tile in grid.items()
        )


    @staticmethod
    def solve_part2(
        parsed_input: ParsedChallengeInput,
    ):
        return Day17.solve_part1(parsed_input, target_tile_types=[WATER_SETTLED])


if __name__ == "__main__":
    Day17().solve_all()
