# https://adventofcode.com/2026/day/2
from solutions.challenge import Challenge


class Day02(Challenge):
    def read_file(self, filename) -> str:
        return super().read_file(filename)

    @staticmethod
    def solve_part1(program: str, find_longest_path: bool = False, waypoints: str = "roygbv"):
        if find_longest_path:
            program = "".join(sorted(program, key=lambda x:"rvbgyo".index(x)))
        curr_pos = 0
        dist = 0
        for instruction in program:
            next_pos = waypoints.index(instruction)
            if curr_pos == next_pos:
                dist += 6
            elif curr_pos < next_pos:
                dist += next_pos - curr_pos
            else:
                dist += len(waypoints) - curr_pos + next_pos
            curr_pos = next_pos
        return dist

    @staticmethod
    def solve_part2(program: str):
        return Day02.solve_part1(program, find_longest_path=True)


if __name__ == "__main__":
    Day02().solve_all()
