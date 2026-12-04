import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day08.python.day08 import Day08
import unittest


class TestDay08(unittest.TestCase):
    def test_part1(self):
        input = Day08().read_file(os.path.join(os.path.dirname(__file__), "day08.test.1.txt"))
        self.assertEqual(Day08.solve_part1(input),14)

    def test_part2_1(self):
        input = Day08().read_file(os.path.join(os.path.dirname(__file__), "day08.test.2.1.txt"))
        self.assertEqual(Day08.solve_part2(input),9)

    def test_part2_2(self):
        input = Day08().read_file(os.path.join(os.path.dirname(__file__), "day08.test.2.2.txt"))
        self.assertEqual(Day08.solve_part2(input),34)


if __name__ == "__main__":
    unittest.main()
