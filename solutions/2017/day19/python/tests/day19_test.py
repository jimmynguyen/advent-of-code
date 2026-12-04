import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day19.python.day19 import Day19
import unittest


class TestDay19(unittest.TestCase):
    def setUp(self) -> None:
        self.input = Day19().read_file(os.path.join(os.path.dirname(__file__), "day19.test.txt"))

    def test_part1(self) -> None:
        output = "ABCDEF"
        actual = Day19.solve_part1(self.input)
        self.assertEqual(actual, output, f"input={self.input}, expected={output}, actual={actual}")

    def test_part2(self) -> None:
        output = 38
        actual = Day19.solve_part2(self.input)
        self.assertEqual(actual, output, f"input={self.input}, expected={output}, actual={actual}")
