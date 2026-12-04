import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day10.python.day10 import Day10
import unittest


class TestDay10(unittest.TestCase):
    def test_part1(self):
        self.assertEqual(Day10.solve("1",5),6)

if __name__ == "__main__":
    unittest.main()
