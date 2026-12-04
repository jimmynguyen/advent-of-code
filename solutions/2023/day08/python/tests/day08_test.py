import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day08.python.day08 import Day08
import unittest


class TestDay08(unittest.TestCase):
    def test_part1_1(self):
        input = Day08().read_file(os.path.join(os.path.dirname(__file__), "day08.test.1.1.txt"))
        self.assertEqual(Day08.solve_part1(input),2)

    def test_part1_2(self):
        input = Day08().read_file(os.path.join(os.path.dirname(__file__), "day08.test.1.2.txt"))
        self.assertEqual(Day08.solve_part1(input),6)

    def test_part2(self):
        input = Day08().read_file(os.path.join(os.path.dirname(__file__), "day08.test.2.txt"))
        self.assertEqual(Day08.solve_part2(input),6)


if __name__ == "__main__":
    unittest.main()
