import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day20.python.day20 import Day20
import unittest


class TestDay20(unittest.TestCase):
    def test_part1(self) -> None:
        self.assertEqual(Day20.solve_part1(Day20().read_file(os.path.join(os.path.dirname(__file__), "day20.test.1.txt"))), 0)

    def test_part2(self) -> None:
        self.assertEqual(Day20.solve_part2(Day20().read_file(os.path.join(os.path.dirname(__file__), "day20.test.2.txt"))), 1)
