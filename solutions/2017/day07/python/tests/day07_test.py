import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day07.python.day07 import Day07
import unittest


class TestDay07(unittest.TestCase):
    def setUp(self) -> None:
        self.input = Day07().read_file(os.path.join(os.path.dirname(__file__), "day07.test.txt"))

    def test_part1(self):
        self.assertEqual(Day07.solve_part1(self.input),"tknk")

    def test_part2(self):
        self.assertEqual(Day07.solve_part2(self.input),60)

if __name__ == "__main__":
    unittest.main()
