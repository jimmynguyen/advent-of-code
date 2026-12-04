import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day03.python.day03 import Day03
import unittest


class TestDay03(unittest.TestCase):
    def setUp(self):
        self.input = Day03().read_file(os.path.join(os.path.dirname(__file__), "day03.test.txt"))

    def test_part1(self):
        self.assertEqual(Day03.solve_part1(self.input), 198)

    def test_part2(self):
        self.assertEqual(Day03.solve_part2(self.input), 230)

if __name__ == "__main__":
    unittest.main()
