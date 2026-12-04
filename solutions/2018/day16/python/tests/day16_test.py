import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day16.python.day16 import Day16
import unittest


class TestDay16(unittest.TestCase):
    def test_part1(self):
        input = Day16().read_file(os.path.join(os.path.dirname(__file__), "day16.test.txt"))
        self.assertEqual(Day16.solve_part1(input), 1)


if __name__ == "__main__":
    unittest.main()
