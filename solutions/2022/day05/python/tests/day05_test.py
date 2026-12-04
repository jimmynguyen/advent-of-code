import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day05.python.day05 import Day05
import unittest


class TestDay05(unittest.TestCase):
    def setUp(self):
        self.input = Day05().read_file(os.path.join(os.path.dirname(__file__), "day05.test.txt"))

    def test_part1(self):
        self.assertEqual(Day05.solve_part1(self.input), "CMZ")

    def test_part2(self):
        self.assertEqual(Day05.solve_part2(self.input), "MCD")

if __name__ == "__main__":
    unittest.main()
