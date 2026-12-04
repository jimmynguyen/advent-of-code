import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day09.python.day09 import Day09
import unittest


class TestDay09(unittest.TestCase):
    def setUp(self):
        self.input = Day09().read_file(os.path.join(os.path.dirname(__file__), "day09.test.txt"))

    def test_part1(self):
        self.assertEqual(Day09.solve_part1(self.input,5),127)

    def test_part2(self):
        self.assertEqual(Day09.solve_part2(self.input,5),62)

if __name__ == "__main__":
    unittest.main()
