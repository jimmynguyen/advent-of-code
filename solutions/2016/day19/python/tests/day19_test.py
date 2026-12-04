import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day19.python.day19 import Day19
import unittest


class TestDay19(unittest.TestCase):
    def test_part1(self):
        self.assertEqual(Day19.solve_part1(5),3)

    def test_part2(self):
        self.assertEqual(Day19.solve_part2(5),2)
        self.assertEqual(Day19.solve_part2(6),3)
        self.assertEqual(Day19.solve_part2(7),5)

if __name__ == "__main__":
    unittest.main()
