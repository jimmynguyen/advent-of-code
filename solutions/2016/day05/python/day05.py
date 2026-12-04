# https://adventofcode.com/2016/day/5
from concurrent.futures import ProcessPoolExecutor
from hashlib import md5
import os

from solutions.challenge import Challenge

_CHUNK_SIZE = 250_000


def _scan_chunk(args: tuple[str, int, int]) -> list[str]:
    door_id, start, end = args
    base = md5(door_id.encode())
    matches: list[str] = []
    for idx in range(start, end):
        h = base.copy()
        h.update(str(idx).encode("ascii"))
        digest = h.digest()
        if digest[0] == 0 and digest[1] == 0 and digest[2] < 0x10:
            matches.append(h.hexdigest())
    return matches


class Day05(Challenge):
    @staticmethod
    def _solve_naive(door_id, part2=False):
        password = [None,None,None,None,None,None,None,None]
        idx = 0
        while any(x is None for x in password):
            hash = md5((door_id+str(idx)).encode()).hexdigest()
            if hash.startswith("0"*5):
                if part2 and hash[5].isnumeric() and int(hash[5]) < len(password) and password[int(hash[5])] is None:
                        password[int(hash[5])] = hash[6]
                elif not part2:
                    password[password.index(None)] = hash[5]
            idx += 1
        return "".join(password)

    @staticmethod
    def _solve_optimized(door_id, part2=False):
        password: list[str | None] = [None] * 8
        filled = 0
        workers = max(1, os.cpu_count() or 1)
        start = 0

        with ProcessPoolExecutor(max_workers=workers) as executor:
            while filled < 8:
                batch = [
                    (door_id, start + i * _CHUNK_SIZE, start + (i + 1) * _CHUNK_SIZE)
                    for i in range(workers)
                ]
                start += workers * _CHUNK_SIZE
                for chunk_matches in executor.map(_scan_chunk, batch):
                    for digest_hex in chunk_matches:
                        if part2:
                            pos_ch = digest_hex[5]
                            if "0" <= pos_ch <= "7":
                                pos = int(pos_ch)
                                if password[pos] is None:
                                    password[pos] = digest_hex[6]
                                    filled += 1
                        else:
                            password[filled] = digest_hex[5]
                            filled += 1
                        if filled == 8:
                            return "".join(password)  # type: ignore[arg-type]
        return "".join(password)  # type: ignore[arg-type]

    @staticmethod
    def solve(door_id, part2=False, soln_version: str = "optimized"):
        match soln_version:
            case "naive":
                return Day05._solve_naive(door_id, part2=part2)
            case "optimized":
                return Day05._solve_optimized(door_id, part2=part2)
            case _:
                raise ValueError(f"Unsupported soln_version={soln_version}")

    @staticmethod
    def solve_part1(input, soln_version: str = "optimized"):
        return Day05.solve(input, soln_version=soln_version)

    @staticmethod
    def solve_part2(input, soln_version: str = "optimized"):
        return Day05.solve(input, part2=True, soln_version=soln_version)


if __name__ == "__main__":
    Day05().solve_all()
