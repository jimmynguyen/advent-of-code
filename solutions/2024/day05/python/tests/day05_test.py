import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day05.python.day05 import Day05
import unittest


class TestDay05(unittest.TestCase):
    def test_part1(self):
        input = Day05().read_file(os.path.join(os.path.dirname(__file__), "day05.test.1.txt"))
        self.assertEqual(Day05.solve_part1(input),143)

    def test_part2(self):
        input = Day05().read_file(os.path.join(os.path.dirname(__file__), "day05.test.2.txt"))
        self.assertEqual(Day05.solve_part2(input),123)


if __name__ == "__main__":
    unittest.main()
