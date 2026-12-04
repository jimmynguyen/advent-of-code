import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day10.python.day10 import Day10
import unittest


class TestDay10(unittest.TestCase):
    def test_part1(self):
        input = Day10().read_file(os.path.join(os.path.dirname(__file__), "day10.test.txt"))
        self.assertEqual(Day10.solve_part1(input, figsize=(2, 1.3)), "HI")

    def test_part2(self):
        input = Day10().read_file(os.path.join(os.path.dirname(__file__), "day10.test.txt"))
        self.assertEqual(Day10.solve_part2(input, figsize=(2, 1.3)), 3)


if __name__ == "__main__":
    unittest.main()
