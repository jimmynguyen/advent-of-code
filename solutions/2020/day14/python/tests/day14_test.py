import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day14.python.day14 import Day14
import unittest


class TestDay14(unittest.TestCase):
    def test_part1(self):
        input = Day14().read_file(os.path.join(os.path.dirname(__file__), "day14.test.1.txt"))
        self.assertEqual(Day14.solve_part1(input),165)

    def test_part2(self):
        input = Day14().read_file(os.path.join(os.path.dirname(__file__), "day14.test.2.txt"))
        self.assertEqual(Day14.solve_part2(input),208)

if __name__ == "__main__":
    unittest.main()
