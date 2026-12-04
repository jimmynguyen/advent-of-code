import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day02.python.day02 import Day02
import unittest


class TestDay02(unittest.TestCase):
    def test_part1(self):
        input = Day02().read_file(os.path.join(os.path.dirname(__file__), "day02.test.txt"))
        self.assertEqual(Day02.solve_part1(input), 16)

    def test_part1_2(self):
        self.assertEqual(Day02.solve_part1("roygbv"), 11)

    def test_part1_3(self):
        self.assertEqual(Day02.solve_part1("vbgyor"), 30)

    def test_part1_4(self):
        self.assertEqual(Day02.solve_part1("vvvvvv"), 35)

    def test_part2(self):
        self.assertEqual(Day02.solve_part2("rybryb"), 32)

    def test_part2_2(self):
        self.assertEqual(Day02.solve_part2("vrvbvg"), 33)

    def test_part2_3(self):
        self.assertEqual(Day02.solve_part2("groovyyoyo"), 55)

    def test_part2_4(self):
        self.assertEqual(Day02.solve_part2("roygbvroygbvroygbv"), 103)


if __name__ == "__main__":
    unittest.main()
