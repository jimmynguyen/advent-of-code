# https://adventofcode.com/2026/day/1
from solutions.challenge import Challenge


class Day01(Challenge):
    def read_file(self, filename) -> list[int]:
        return list(map(int, super().read_file(filename)))

    @staticmethod
    def solve(ids: list[int], find_least_common: bool = False, num_ids: int = 3):
        id_counts = {}
        for id in ids:
            if id in id_counts:
                id_counts[id] += 1
            else:
                id_counts[id] = 1
        result = 1
        for id, _ in sorted(id_counts.items(), key=lambda x:x[1], reverse=(not find_least_common))[:num_ids]:
            result *= id
        return result

    @staticmethod
    def solve_part1(ids: list[int]):
        return Day01.solve(ids)

    @staticmethod
    def solve_part2(ids: list[int], find_least_common: bool = True):
        return Day01.solve(ids, find_least_common)


if __name__ == "__main__":
    Day01().solve_all()
