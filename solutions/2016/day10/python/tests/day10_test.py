import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day10.python.day10 import Day10
import unittest


class TestDay10(unittest.TestCase):
    def setUp(self) -> None:
        self.input = Day10().read_file(os.path.join(os.path.dirname(__file__), "day10.test.txt"))

    def test_part1(self):
        self.assertEqual(Day10.solve_part1(self.input,{3,5}),0)

    def test_part2(self):
        self.assertEqual(Day10.solve_part2(self.input),30)

if __name__ == "__main__":
    unittest.main()
