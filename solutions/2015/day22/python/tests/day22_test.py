import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day22.python.day22 import Day22
import unittest


class TestDay22(unittest.TestCase):
    def test_part1(self):
        input = Day22().read_file(os.path.join(os.path.dirname(__file__), "day22.test.1.txt"))
        self.assertEqual(Day22.solve_part1(input,hit_points=10,mana=250),226)
        input = Day22().read_file(os.path.join(os.path.dirname(__file__), "day22.test.2.txt"))
        self.assertEqual(Day22.solve_part1(input,hit_points=10,mana=250),641)

if __name__ == "__main__":
    unittest.main()
