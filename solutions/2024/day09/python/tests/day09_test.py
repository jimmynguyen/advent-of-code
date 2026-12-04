import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day09.python.day09 import Day09
import unittest


class TestDay09(unittest.TestCase):
    def test_part1(self):
        input = Day09().read_file(os.path.join(os.path.dirname(__file__), "day09.test.1.txt"))
        self.assertEqual(Day09.solve_part1(input),1928)

    def test_part2(self):
        input = Day09().read_file(os.path.join(os.path.dirname(__file__), "day09.test.2.txt"))
        self.assertEqual(Day09.solve_part2(input),2858)


if __name__ == "__main__":
    unittest.main()
