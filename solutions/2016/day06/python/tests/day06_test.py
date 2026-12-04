import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day06.python.day06 import Day06
import unittest


class TestDay06(unittest.TestCase):
    def setUp(self) -> None:
        self.input = Day06().read_file(os.path.join(os.path.dirname(__file__), "day06.test.txt"))

    def test_part1(self):
        self.assertEqual(Day06.solve_part1(self.input),"easter")

    def test_part2(self):
        self.assertEqual(Day06.solve_part2(self.input),"advent")

if __name__ == "__main__":
    unittest.main()
