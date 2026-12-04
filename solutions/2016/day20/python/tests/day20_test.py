import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day20.python.day20 import Day20
import unittest


class TestDay20(unittest.TestCase):
    def setUp(self):
        self.input = Day20().read_file(os.path.join(os.path.dirname(__file__), "day20.test.txt"))

    def test_part1(self):
        self.assertEqual(Day20.solve_part1(self.input),3)

    def test_part2(self):
        self.assertEqual(Day20.solve_part2(self.input,10),2)

if __name__ == "__main__":
    unittest.main()
