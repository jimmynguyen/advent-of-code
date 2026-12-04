import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day02.python.day02 import Day02
import unittest


class TestDay02(unittest.TestCase):
    def setUp(self):
        self.input = Day02().read_file(os.path.join(os.path.dirname(__file__), "day02.test.txt"))

    def test_part1(self):
        self.assertEqual(Day02.solve_part1(self.input), 150)

    def test_part2(self):
        self.assertEqual(Day02.solve_part2(self.input), 900)

if __name__ == "__main__":
    unittest.main()
