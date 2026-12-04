import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day01.python.day01 import Day01
import unittest


class TestDay01(unittest.TestCase):
    def setUp(self):
        self.input = Day01().read_file(os.path.join(os.path.dirname(__file__), "day01.test.txt"))

    def test_part1(self):
        self.assertEqual(Day01.solve_part1(self.input),514579)

    def test_part2(self):
        self.assertEqual(Day01.solve_part2(self.input),241861950)

if __name__ == "__main__":
    unittest.main()
