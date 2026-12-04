import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day06.python.day06 import Day06
import unittest


class TestDay06(unittest.TestCase):
    def test_part1(self):
        self.assertEqual(Day06.solve_part1(Day06().read_file(os.path.join(os.path.dirname(__file__), "day06.test.1.txt"))),998996)

    def test_part2(self):
        self.assertEqual(Day06.solve_part2(Day06().read_file(os.path.join(os.path.dirname(__file__), "day06.test.2.txt"))),2000000)

if __name__ == "__main__":
    unittest.main()
