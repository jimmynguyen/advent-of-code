import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day04.python.day04 import Day04
import unittest


class TestDay04(unittest.TestCase):
    def setUp(self) -> None:
        self.input = Day04().read_file(os.path.join(os.path.dirname(__file__), "day04.test.txt"))

    def test_part1(self):
        self.assertEqual(Day04.solve_part1(self.input),1514)

if __name__ == "__main__":
    unittest.main()
