# https://adventofcode.com/2020/day/15
import numpy as np
from numba import njit
from solutions.challenge import Challenge


@njit
def _play_memory_game(sequence: np.ndarray, nth_number: int) -> int:
    if nth_number <= len(sequence):
        return int(sequence[nth_number - 1])

    size = nth_number
    for val in sequence:
        if val + 1 > size:
            size = val + 1

    last_seen = np.full(size, -1, dtype=np.int32)
    for i in range(len(sequence) - 1):
        last_seen[sequence[i]] = i

    last_number = int(sequence[-1])
    for i in range(len(sequence), nth_number):
        prev_idx = last_seen[last_number]
        last_seen[last_number] = i - 1
        if prev_idx == -1:
            last_number = 0
        else:
            last_number = (i - 1) - prev_idx
    return last_number


class Day15(Challenge):
    def read_file(self,filename):
        return [int(x) for x in super().read_file(filename).split(",")]

    @staticmethod
    def _solve_naive(sequence, nth_number):
        age = dict()
        last_number = None
        for i in range(nth_number):
            if i < len(sequence):
                last_number = sequence[i]
                age[last_number] = [i]
            else:
                if len(age[last_number]) == 1:
                    last_number = 0
                else:
                    last_number = age[last_number][1] - age[last_number][0]
                if last_number not in age:
                    age[last_number] = [i]
                else:
                    age[last_number] = [age[last_number][-1],i]
        return last_number

    @staticmethod
    def solve(sequence, nth_number, soln_version: str = "optimized"):
        match soln_version:
            case "naive":
                return Day15._solve_naive(sequence, nth_number)
            case "optimized":
                return int(_play_memory_game(np.array(sequence, dtype=np.int64), nth_number))
            case _:
                raise ValueError(f"Unsupported soln_version={soln_version}")

    @staticmethod
    def solve_part1(input, soln_version: str = "optimized"):
        return Day15.solve(input, 2020, soln_version=soln_version)

    @staticmethod
    def solve_part2(input, soln_version: str = "optimized"):
        return Day15.solve(input, 30000000, soln_version=soln_version)


if __name__ == "__main__":
    Day15().solve_all()
