# https://adventofcode.com/2017/day/15
from typing import Optional, Tuple

from numba import njit
from solutions.challenge import Challenge


@njit
def _count_matching_pairs(
    a: int,
    b: int,
    n: int,
    mult_a: int,
    mult_b: int,
    crit_a: int,
    crit_b: int,
) -> int:
    mod = 2147483647
    num_pairs = 0
    for _ in range(n):
        a = (a * mult_a) % mod
        while crit_a > 1 and a % crit_a != 0:
            a = (a * mult_a) % mod
        b = (b * mult_b) % mod
        while crit_b > 1 and b % crit_b != 0:
            b = (b * mult_b) % mod
        if (a & 0xFFFF) == (b & 0xFFFF):
            num_pairs += 1
    return num_pairs


class Day15(Challenge):
    def read_file(self, filename) -> Tuple[int, int]:
        return tuple(int(x.split("starts with ")[1]) for x in super().read_file(filename))

    @staticmethod
    def _solve_naive(
        generators_state: Tuple[int, int],
        n: int,
        multipliers: Tuple[int, int],
        criteria: Optional[Tuple[int, int]],
    ) -> int:
        num_pairs = 0
        generators_vals = ([], [])
        idx_pair = 0
        while idx_pair < n:
            generators_state = tuple(map(lambda i: (generators_state[i] * multipliers[i]) % 2147483647, range(len(generators_state))))
            for i in range(len(generators_vals)):
                if criteria is None or generators_state[i] % criteria[i] == 0:
                    generators_vals[i].append(generators_state[i])
            if all(len(x) > idx_pair for x in generators_vals):
                binaries = tuple(map(lambda x: bin(x)[-16:].zfill(16), [x[idx_pair] for x in generators_vals]))
                if binaries[0] == binaries[1]:
                    num_pairs += 1
                idx_pair += 1
        return num_pairs

    @staticmethod
    def solve_part1(
        generators_state: Tuple[int, int],
        n: int=int(4e7),
        multipliers: Tuple[int, int]=(16807, 48271),
        criteria: Optional[Tuple[int, int]]=None,
        soln_version: str = "optimized",
    ) -> int:
        match soln_version:
            case "naive":
                return Day15._solve_naive(generators_state, n, multipliers, criteria)
            case "optimized":
                crit_a, crit_b = criteria if criteria is not None else (1, 1)
                return int(_count_matching_pairs(
                    generators_state[0],
                    generators_state[1],
                    n,
                    multipliers[0],
                    multipliers[1],
                    crit_a,
                    crit_b,
                ))
            case _:
                raise ValueError(f"Unsupported soln_version={soln_version}")

    @staticmethod
    def solve_part2(
        generators_state: Tuple[int, int],
        n: int=int(5e6),
        criteria: Tuple[int, int]=(4,8),
        soln_version: str = "optimized",
    ) -> int:
        return Day15.solve_part1(generators_state, n=n, criteria=criteria, soln_version=soln_version)


if __name__ == "__main__":
    Day15().solve_all()
