import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day12.python.day12 import Day12
import unittest


class TestDay12(unittest.TestCase):
    def setUp(self):
        self.input = Day12().read_file(os.path.join(os.path.dirname(__file__), "day12.test.txt"))

    def test_part1(self):
        self.assertEqual(Day12.solve_part1(self.input),25)

    def test_part2(self):
        self.assertEqual(Day12.solve_part2(self.input),286)

if __name__ == "__main__":
    unittest.main()
