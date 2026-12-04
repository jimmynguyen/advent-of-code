import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day18.python.day18 import Day18
import unittest


class TestDay18(unittest.TestCase):
    def test_part1(self) -> None:
        input = Day18().read_file(os.path.join(os.path.dirname(__file__), "day18.test.1.txt"))
        output = 4
        actual = Day18.solve_part1(input)
        self.assertEqual(actual, output, f"input={input}, expected={output}, actual={actual}")

    def test_part2(self) -> None:
        input = Day18().read_file(os.path.join(os.path.dirname(__file__), "day18.test.2.txt"))
        output = 3
        actual = Day18.solve_part2(input)
        self.assertEqual(actual, output, f"input={input}, expected={output}, actual={actual}")
