import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day14.python.day14 import Day14
import unittest


class TestDay14(unittest.TestCase):
    def test_part1(self):
        self.assertEqual(Day14.solve_part1("abc"),22728)

    def test_part2(self):
        self.assertEqual(Day14.solve_part2("abc"),22551)

if __name__ == "__main__":
    unittest.main()
