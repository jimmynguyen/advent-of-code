# https://adventofcode.com/2016/day/14
from concurrent.futures import ProcessPoolExecutor
from hashlib import md5
import os
import re

from solutions.challenge import Challenge

_TRIPLET_RE = re.compile(r"(.)\1\1")
_QUINTET_RE = re.compile(r"(.)\1\1\1\1")
_CHUNK_SIZE = 512


def _stretched_hash(seed: str, num_stretches: int = 2016) -> str:
    h = md5(seed.encode("ascii")).hexdigest()
    for _ in range(num_stretches):
        h = md5(h.encode("ascii")).hexdigest()
    return h


def _scan_stretched_chunk(
    args: tuple[str, int, int, int],
) -> list[tuple[int, str, str, set[str]]]:
    salt, start, end, num_stretches = args
    results: list[tuple[int, str, str, set[str]]] = []
    for idx in range(start, end):
        digest = _stretched_hash(f"{salt}{idx}", num_stretches)
        m_trip = _TRIPLET_RE.search(digest)
        if m_trip is not None:
            triplet = m_trip.group(1)
            quintets = set(_QUINTET_RE.findall(digest))
            results.append((idx, digest, triplet, quintets))
    return results


class Day14(Challenge):
    @staticmethod
    def _get_triplet_naive(hash):
        triplet_idx = [i for i in range(len(hash)-2) if hash[i] == hash[i+1] and hash[i] == hash[i+2]]
        return None if len(triplet_idx) == 0 else hash[triplet_idx[0]]

    @staticmethod
    def _get_quintet_naive(hash):
        quintet_idx = [i for i in range(len(hash)-4) if hash[i] == hash[i+1] and hash[i] == hash[i+2] and hash[i] == hash[i+3] and hash[i] == hash[i+4]]
        return None if len(quintet_idx) == 0 else hash[quintet_idx[0]]

    @staticmethod
    def get_triplet(hash):
        m = _TRIPLET_RE.search(hash)
        return None if m is None else m.group(1)

    @staticmethod
    def get_quintet(hash):
        m = _QUINTET_RE.search(hash)
        return None if m is None else m.group(1)

    @staticmethod
    def get_hash(x):
        return md5(x.encode("ascii")).hexdigest()

    @staticmethod
    def get_stretched_hash(x, num_stretches=2016):
        return _stretched_hash(x, num_stretches)

    @staticmethod
    def _process_candidate(
        idx: int,
        digest: str,
        triplet: str | None,
        quintets: set[str],
        triplets: dict[str, list[tuple[int, str]]],
        keys: list[int],
        verbose: bool,
    ) -> None:
        for q in quintets:
            if q in triplets:
                for _idx, _hash in triplets[q]:
                    if idx <= _idx + 1000:
                        if verbose:
                            print(_idx, _hash, idx, digest)
                        keys.append(_idx)
                triplets.pop(q)
        if triplet is not None:
            triplets.setdefault(triplet, []).append((idx, digest))

    @staticmethod
    def _solve_naive(salt, get_hash, num_keys=64, verbose=False):
        idx = 0
        triplets = {}
        keys = []
        while len(keys) < num_keys:
            hash = get_hash(salt+str(idx))
            quintet = Day14._get_quintet_naive(hash)
            if quintet is not None and quintet in triplets:
                for _idx,_hash in triplets[quintet]:
                    if idx <= _idx + 1000:
                        if verbose: print(_idx,_hash,idx,hash)
                        keys.append(_idx)
                triplets.pop(quintet)
            triplet = Day14._get_triplet_naive(hash)
            if triplet is not None:
                if triplet not in triplets:
                    triplets[triplet] = []
                triplets[triplet].append((idx,hash))
            idx += 1
        return keys[num_keys-1]

    @staticmethod
    def _solve_optimized(salt, get_hash, num_keys=64, verbose=False):
        triplets: dict[str, list[tuple[int, str]]] = {}
        keys: list[int] = []

        if get_hash is Day14.get_stretched_hash:
            workers = max(1, os.cpu_count() or 1)
            start = 0
            with ProcessPoolExecutor(max_workers=workers) as executor:
                while len(keys) < num_keys:
                    batch = [
                        (salt, start + i * _CHUNK_SIZE, start + (i + 1) * _CHUNK_SIZE, 2016)
                        for i in range(workers)
                    ]
                    start += workers * _CHUNK_SIZE
                    for chunk_hits in executor.map(_scan_stretched_chunk, batch):
                        for idx, digest, triplet, quintets in chunk_hits:
                            Day14._process_candidate(
                                idx, digest, triplet, quintets, triplets, keys, verbose
                            )
                            if len(keys) >= num_keys:
                                return sorted(keys)[num_keys - 1]
            return sorted(keys)[num_keys - 1]

        idx = 0
        while len(keys) < num_keys:
            digest = get_hash(f"{salt}{idx}")
            m_trip = _TRIPLET_RE.search(digest)
            triplet = None if m_trip is None else m_trip.group(1)
            quintets = set(_QUINTET_RE.findall(digest)) if triplet is not None else set()
            Day14._process_candidate(
                idx, digest, triplet, quintets, triplets, keys, verbose
            )
            idx += 1
        return sorted(keys)[num_keys - 1]

    @staticmethod
    def solve(salt, get_hash, num_keys=64, verbose=False, soln_version: str = "optimized"):
        match soln_version:
            case "naive":
                return Day14._solve_naive(salt, get_hash, num_keys=num_keys, verbose=verbose)
            case "optimized":
                return Day14._solve_optimized(salt, get_hash, num_keys=num_keys, verbose=verbose)
            case _:
                raise ValueError(f"Unsupported soln_version={soln_version}")

    @staticmethod
    def solve_part1(salt, soln_version: str = "optimized"):
        return Day14.solve(salt, get_hash=Day14.get_hash, soln_version=soln_version)

    @staticmethod
    def solve_part2(salt, soln_version: str = "optimized"):
        return Day14.solve(salt, get_hash=Day14.get_stretched_hash, soln_version=soln_version)


if __name__ == "__main__":
    Day14().solve_all()
