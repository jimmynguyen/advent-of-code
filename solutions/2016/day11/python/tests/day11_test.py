import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day11.python.day11 import Day11
import unittest


class TestDay11(unittest.TestCase):
    def setUp(self) -> None:
        self.input = Day11().read_file(os.path.join(os.path.dirname(__file__), "day11.test.txt"))

    def test_part1(self):
        self.assertEqual(Day11.solve_part1(self.input),11)

if __name__ == "__main__":
    unittest.main()
