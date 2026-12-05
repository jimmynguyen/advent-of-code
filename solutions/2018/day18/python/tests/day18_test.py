from contextlib import redirect_stdout
from io import StringIO
import os
import sys
import unittest

import numpy as np

sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day18.python.day18 import Day18


class TestDay18(unittest.TestCase):
    def test_draw_grid(self):
        grid = np.zeros((2, 3), dtype=int)
        grid[0, 1] = 1
        grid[1, 2] = 2
        output = StringIO()

        with redirect_stdout(output):
            Day18.draw_grid(grid)

        self.assertEqual(output.getvalue(), ".|.\n..#\n")

    def test_part1(self):
        grid = Day18().read_file(
            os.path.join(os.path.dirname(__file__), "day18.test.txt")
        )
        self.assertEqual(Day18.solve_part1(grid), 1147)


if __name__ == "__main__":
    unittest.main()
