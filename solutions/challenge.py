import inspect
import os
from pathlib import Path
from typing import Any, Optional


class Challenge:
    @staticmethod
    def solve_part1(input: Any):
        raise NotImplementedError()

    @staticmethod
    def solve_part2(input: Any):
        raise NotImplementedError()

    def read_file(self, filename: str, delimiter: str="\n", strip: bool=True):
        if not os.path.exists(filename):
            return None

        with open(filename) as file:
            lines = [x.strip() if strip else x.rstrip("\n") for x in file.readlines()]
            if delimiter != "\n":
                lines = "\n".join(lines).split(delimiter)
            return lines if len(lines) > 1 else lines[0]

    def _infer_year(self) -> str:
        solutions_dir = Path(__file__).resolve().parent
        try:
            cls_file = Path(inspect.getfile(self.__class__)).resolve()
            rel = cls_file.relative_to(solutions_dir)
            if len(rel.parts) >= 2 and rel.parts[0].isdigit():
                return rel.parts[0]
        except (TypeError, ValueError):
            pass
        return os.path.basename(os.getcwd())

    def solve_all(self, input: Optional[Any]=None):
        classname = self.__class__.__name__.lower()
        year = self._infer_year()
        filename = os.path.join(os.path.dirname(__file__), "inputs", year, f"{classname}.txt")
        print(f"{year} {classname} part 1 answer:",self.solve_part1(self.read_file(filename) if input is None else input))
        print(f"{year} {classname} part 2 answer:",self.solve_part2(self.read_file(filename) if input is None else input))
