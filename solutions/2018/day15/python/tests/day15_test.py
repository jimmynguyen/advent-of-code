import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../../..")))
from day15.python.day15 import Day15
import unittest


class TestDay15(unittest.TestCase):
    def test_part1_1(self):
        lines = """
            ####
            #GE#
            ####"""
        lines = [line.strip() for line in lines.split() if len(line.strip()) > 0]
        parsed_input = Day15().parse_input(lines)
        self.assertEqual(Day15.solve_part1(parsed_input, verbose=False), 134)


    def test_part1_2(self):
        lines = """
            #######
            #.G...#
            #...EG#
            #.#.#G#
            #..G#E#
            #.....#
            #######"""
        lines = [line.strip() for line in lines.split() if len(line.strip()) > 0]
        parsed_input = Day15().parse_input(lines)
        self.assertEqual(Day15.solve_part1(parsed_input, verbose=False), 27730)


    def test_part1_3(self):
        lines = """
            #######
            #G..#E#
            #E#E.E#
            #G.##.#
            #...#E#
            #...E.#
            #######"""
        lines = [line.strip() for line in lines.split() if len(line.strip()) > 0]
        parsed_input = Day15().parse_input(lines)
        self.assertEqual(Day15.solve_part1(parsed_input, verbose=False), 36334)


    def test_part1_4(self):
        lines = """
            #######
            #E..EG#
            #.#G.E#
            #E.##E#
            #G..#.#
            #..E#.#
            #######"""
        lines = [line.strip() for line in lines.split() if len(line.strip()) > 0]
        parsed_input = Day15().parse_input(lines)
        self.assertEqual(Day15.solve_part1(parsed_input, verbose=False), 39514)


    def test_part1_5(self):
        lines = """
            #######
            #E.G#.#
            #.#G..#
            #G.#.G#
            #G..#.#
            #...E.#
            #######"""
        lines = [line.strip() for line in lines.split() if len(line.strip()) > 0]
        parsed_input = Day15().parse_input(lines)
        self.assertEqual(Day15.solve_part1(parsed_input, verbose=False), 27755)


    def test_part1_6(self):
        lines = """
            #######
            #.E...#
            #.#..G#
            #.###.#
            #E#G#G#
            #...#G#
            #######"""
        lines = [line.strip() for line in lines.split() if len(line.strip()) > 0]
        parsed_input = Day15().parse_input(lines)
        self.assertEqual(Day15.solve_part1(parsed_input, verbose=False), 28944)


    def test_part1_7(self):
        lines = """
            #########
            #G......#
            #.E.#...#
            #..##..G#
            #...##..#
            #...#...#
            #.G...G.#
            #.....G.#
            #########"""
        lines = [line.strip() for line in lines.split() if len(line.strip()) > 0]
        parsed_input = Day15().parse_input(lines)
        self.assertEqual(Day15.solve_part1(parsed_input, verbose=False), 18740)


    def test_part2_1(self):
        lines = """
            #######
            #.G...#
            #...EG#
            #.#.#G#
            #..G#E#
            #.....#
            #######"""
        lines = [line.strip() for line in lines.split() if len(line.strip()) > 0]
        parsed_input = Day15().parse_input(lines)
        self.assertEqual(Day15.solve_part2(parsed_input, min_elf_attack_power=15, verbose=False), 4988)


    def test_part2_2(self):
        lines = """
            #######
            #E..EG#
            #.#G.E#
            #E.##E#
            #G..#.#
            #..E#.#
            #######"""
        lines = [line.strip() for line in lines.split() if len(line.strip()) > 0]
        parsed_input = Day15().parse_input(lines)
        self.assertEqual(Day15.solve_part2(parsed_input, min_elf_attack_power=4, verbose=False), 31284)


    def test_part2_3(self):
        lines = """
            #######
            #E.G#.#
            #.#G..#
            #G.#.G#
            #G..#.#
            #...E.#
            #######"""
        lines = [line.strip() for line in lines.split() if len(line.strip()) > 0]
        parsed_input = Day15().parse_input(lines)
        self.assertEqual(Day15.solve_part2(parsed_input, min_elf_attack_power=15, verbose=False), 3478)


    def test_part2_4(self):
        lines = """
            #######
            #.E...#
            #.#..G#
            #.###.#
            #E#G#G#
            #...#G#
            #######"""
        lines = [line.strip() for line in lines.split() if len(line.strip()) > 0]
        parsed_input = Day15().parse_input(lines)
        self.assertEqual(Day15.solve_part2(parsed_input, min_elf_attack_power=12, verbose=False), 6474)


    def test_part2_5(self):
        lines = """
            #########
            #G......#
            #.E.#...#
            #..##..G#
            #...##..#
            #...#...#
            #.G...G.#
            #.....G.#
            #########"""
        lines = [line.strip() for line in lines.split() if len(line.strip()) > 0]
        parsed_input = Day15().parse_input(lines)
        self.assertEqual(Day15.solve_part2(parsed_input, min_elf_attack_power=34, verbose=False), 1140)


if __name__ == "__main__":
    unittest.main()
