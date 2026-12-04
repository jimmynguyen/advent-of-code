import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day01.python.day01 import Day01
import unittest


class TestDay01(unittest.TestCase):
    def test_part1(self):
        input = Day01().read_file(os.path.join(os.path.dirname(__file__), "day01.test.txt"))
        self.assertEqual(Day01.solve_part1(input),186276)

    def test_part2(self):
        input = Day01().read_file(os.path.join(os.path.dirname(__file__), "day01.test.txt"))
        self.assertEqual(Day01.solve_part2(input),193050)


if __name__ == "__main__":
    unittest.main()
