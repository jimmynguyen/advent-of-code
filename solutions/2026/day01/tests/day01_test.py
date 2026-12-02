from day01.day01 import Day01
import unittest


class TestDay01(unittest.TestCase):
    def test_part1(self):
        input = Day01().read_file("day01/tests/day01.test.txt")
        self.assertEqual(Day01.solve_part1(input),186276)

    def test_part2(self):
        input = Day01().read_file("day01/tests/day01.test.txt")
        self.assertEqual(Day01.solve_part2(input),193050)


if __name__ == "__main__":
    unittest.main()
