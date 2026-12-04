import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day02.python.day02 import Day02
import unittest


class TestDay02(unittest.TestCase):
    def test_part1(self):
        input = Day02().read_file(os.path.join(os.path.dirname(__file__), "day02.test.1.txt"))
        self.assertEqual(Day02.solve_part1(input),8)

    def test_part2(self):
        input = Day02().read_file(os.path.join(os.path.dirname(__file__), "day02.test.2.txt"))
        self.assertEqual(Day02.solve_part2(input),2286)

if __name__ == "__main__":
    unittest.main()
