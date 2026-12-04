import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day12.python.day12 import Day12
import unittest


class TestDay12(unittest.TestCase):
    def setUp(self):
        self.inputs = [Day12().read_file(os.path.join(os.path.dirname(__file__), f"day12.test.{i + 1}.txt")) for i in range(3)]

    def test_part1(self):
        for input, output in zip(self.inputs, [10, 19, 226]):
            self.assertEqual(Day12.solve_part1(input), output)

    def test_part2(self):
        for input, output in zip(self.inputs, [36, 103, 3509]):
            self.assertEqual(Day12.solve_part2(input), output)

if __name__ == "__main__":
    unittest.main()
