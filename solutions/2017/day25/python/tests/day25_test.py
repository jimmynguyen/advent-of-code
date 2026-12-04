import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day25.python.day25 import Day25
import unittest


class TestDay25(unittest.TestCase):
    def setUp(self):
        self.input = Day25().read_file(os.path.join(os.path.dirname(__file__), "day25.test.txt"))

    def test_part1(self):
        self.assertEqual(Day25.solve_part1(self.input), 3)

    # def test_part2(self):
    #     self.assertEqual(Day25.solve_part2(self.input), 19)

if __name__ == "__main__":
    unittest.main()
