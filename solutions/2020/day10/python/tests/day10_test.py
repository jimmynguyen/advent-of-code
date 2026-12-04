import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day10.python.day10 import Day10
import unittest


class TestDay10(unittest.TestCase):
    def test_part1(self):
        input = Day10().read_file(os.path.join(os.path.dirname(__file__), "day10.test.1.txt"))
        self.assertEqual(Day10.solve_part1(input),35)
        input = Day10().read_file(os.path.join(os.path.dirname(__file__), "day10.test.2.txt"))
        self.assertEqual(Day10.solve_part1(input),220)

    def test_part2(self):
        input = Day10().read_file(os.path.join(os.path.dirname(__file__), "day10.test.3.txt"))
        self.assertEqual(Day10.solve_part2(input),8)
        input = Day10().read_file(os.path.join(os.path.dirname(__file__), "day10.test.4.txt"))
        self.assertEqual(Day10.solve_part2(input),19208)

if __name__ == "__main__":
    unittest.main()
