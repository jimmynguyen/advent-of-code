import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day18.python.day18 import Day18
import unittest


class TestDay18(unittest.TestCase):
    def setUp(self):
        self.input = Day18().read_file(os.path.join(os.path.dirname(__file__), "day18.test.txt"))

    def test_part1(self):
        self.assertEqual(Day18.solve(self.input,(4,False)),4)

    def test_part2(self):
        self.assertEqual(Day18.solve(self.input,(5,True)),17)

if __name__ == "__main__":
    unittest.main()
