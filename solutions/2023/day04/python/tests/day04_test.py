import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day04.python.day04 import Day04
import unittest


class TestDay04(unittest.TestCase):
    def test_part1(self):
        input = Day04().read_file(os.path.join(os.path.dirname(__file__), "day04.test.1.txt"))
        self.assertEqual(Day04.solve_part1(input),13)

    def test_part2(self):
        input = Day04().read_file(os.path.join(os.path.dirname(__file__), "day04.test.2.txt"))
        self.assertEqual(Day04.solve_part2(input),30)


if __name__ == "__main__":
    unittest.main()
