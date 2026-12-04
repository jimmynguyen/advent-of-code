import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day23.python.day23 import Day23
import unittest


class TestDay23(unittest.TestCase):
    def setUp(self):
        self.input = Day23().read_file(os.path.join(os.path.dirname(__file__), "day23.test.txt"))

    def test_part1(self):
        self.assertEqual(Day23.solve_part1(self.input,simplify=False),3)

if __name__ == "__main__":
    unittest.main()
