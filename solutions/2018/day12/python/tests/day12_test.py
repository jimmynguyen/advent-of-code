import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day12.python.day12 import Day12
import unittest


class TestDay12(unittest.TestCase):
    def test_part1(self):
        parsed_input = Day12().read_file(os.path.join(os.path.dirname(__file__), "day12.test.txt"))
        self.assertEqual(Day12.solve_part1(parsed_input), 325)


if __name__ == "__main__":
    unittest.main()
