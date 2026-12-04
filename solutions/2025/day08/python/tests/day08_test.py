import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day08.python.day08 import Day08
import unittest


class TestDay08(unittest.TestCase):
    def test_part1(self):
        input = Day08().read_file(os.path.join(os.path.dirname(__file__), "day08.test.txt"))
        self.assertEqual(Day08.solve_part1(input, num_connections_threshold=10), 40)

    def test_part2(self):
        input = Day08().read_file(os.path.join(os.path.dirname(__file__), "day08.test.txt"))
        self.assertEqual(Day08.solve_part2(input), 25272)


if __name__ == "__main__":
    unittest.main()
