import os
import sys
from collections import defaultdict

sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day17.python.day17 import CLAY, SAND, WATER_FLOWING, Day17
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day17.python.day17 import COORDS_WATER_SPRING, WATER_SPRING
import unittest


class TestDay17(unittest.TestCase):
    def test_assert_grid_in_sync(self):
        grid = {
            (1, 1): CLAY,
            (1, 2): WATER_FLOWING,
            (1, 3): SAND,
        }
        blocked_coords = {(1, 1), (1, 2)}

        Day17.assert_grid_in_sync(grid, blocked_coords)

    def test_assert_grid_in_sync_raises_for_mismatch(self):
        grid = {(1, 1): CLAY}
        blocked_coords = {(1, 2)}

        with self.assertRaises(AssertionError):
            Day17.assert_grid_in_sync(grid, blocked_coords)

    def test_part1(self):
        input = Day17().read_file(os.path.join(os.path.dirname(__file__), "day17.test.txt"))
        self.assertEqual(Day17.solve_part1(input), 57)

    def test_spill_does_not_overwrite_clay_boundary(self):
        clay = {
            (1, 498),
            (1, 502),
            (2, 498),
            (2, 500),
            (2, 501),
            (2, 502),
        }
        grid = defaultdict(lambda: SAND)
        for coords in clay:
            grid[coords] = CLAY
        grid[COORDS_WATER_SPRING] = WATER_SPRING

        result = Day17.solve_part1((grid, set(clay)))

        self.assertEqual(result, 4)
        self.assertEqual(grid[(1, 502)], CLAY)

    def test_part2(self):
        input = Day17().read_file(os.path.join(os.path.dirname(__file__), "day17.test.txt"))
        self.assertEqual(Day17.solve_part2(input), 29)


if __name__ == "__main__":
    unittest.main()
