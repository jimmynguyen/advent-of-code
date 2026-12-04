import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day15.python.day15 import Day15
import unittest


class TestDay15(unittest.TestCase):
    def setUp(self):
        self.input = Day15().read_file(os.path.join(os.path.dirname(__file__), "day15.test.txt"))

    def test_part1(self):
        self.assertEqual(Day15.solve_part1(self.input),62842880)

    def test_part2(self):
        self.assertEqual(Day15.solve_part2(self.input),57600000)

if __name__ == "__main__":
    unittest.main()
