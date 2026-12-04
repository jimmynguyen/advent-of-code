import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day19.python.day19 import Day19
import unittest


class TestDay19(unittest.TestCase):
    def test_part1(self):
        input = Day19().read_file(os.path.join(os.path.dirname(__file__), "day19.test.1.txt"))
        self.assertEqual(Day19.solve_part1(input),4)
        input = Day19().read_file(os.path.join(os.path.dirname(__file__), "day19.test.2.txt"))
        self.assertEqual(Day19.solve_part1(input),7)

    def test_part2(self):
        input = Day19().read_file(os.path.join(os.path.dirname(__file__), "day19.test.3.txt"))
        self.assertEqual(Day19.solve_part2(input),3)
        input = Day19().read_file(os.path.join(os.path.dirname(__file__), "day19.test.4.txt"))
        self.assertEqual(Day19.solve_part2(input),6)

if __name__ == "__main__":
    unittest.main()
