import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day21.python.day21 import Day21
import unittest


class TestDay21(unittest.TestCase):
    def setUp(self):
        self.input = Day21().read_file(os.path.join(os.path.dirname(__file__), "day21.test.txt"))

    def test_part1(self):
        self.assertEqual(Day21.solve_part1(self.input,"abcde"),"decab")

    def test_part2(self):
        self.assertEqual(Day21.solve_part2(self.input,"decab"),"abcde")

if __name__ == "__main__":
    unittest.main()
