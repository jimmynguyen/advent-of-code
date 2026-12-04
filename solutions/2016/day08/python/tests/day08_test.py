import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day08.python.day08 import Day08
import unittest


class TestDay08(unittest.TestCase):
    def setUp(self) -> None:
        self.input = Day08().read_file(os.path.join(os.path.dirname(__file__), "day08.test.txt"))

    def test_part1(self):
        self.assertEqual(Day08.solve_part1(self.input,width=7,height=3),6)

if __name__ == "__main__":
    unittest.main()
