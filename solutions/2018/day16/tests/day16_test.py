from day16.day16 import Day16
import unittest


class TestDay16(unittest.TestCase):
    def test_part1(self):
        input = Day16().read_file("day16/tests/day16.test.txt")
        self.assertEqual(Day16.solve_part1(input), 1)


if __name__ == "__main__":
    unittest.main()
