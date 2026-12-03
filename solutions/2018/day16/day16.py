# https://adventofcode.com/2018/day/16
from solutions.challenge import Challenge


Registers = tuple[int, int, int, int]
Instruction = tuple[int, int, int, int]
Sample = tuple[Registers, Instruction, Registers]
ParsedChallengeInput = tuple[list[Sample], list[Instruction]]


class Operation:
    @staticmethod
    def addr(reg_a: int, reg_b: int, reg_c: int, registers: dict[int, int]):
        """
        addr (add register) stores into register C the result of adding register A and register B.
        """
        if reg_a not in registers or reg_b not in registers or reg_c not in registers:
            raise ValueError("Invalid register index")
        registers[reg_c] = registers[reg_a] + registers[reg_b]

    @staticmethod
    def addi(reg_a: int, val_b: int, reg_c: int, registers: dict[int, int]):
        """
        addi (add immediate) stores into register C the result of adding register A and value B.
        """
        if reg_a not in registers or reg_c not in registers:
            raise ValueError("Invalid register index")
        registers[reg_c] = registers[reg_a] + val_b

    @staticmethod
    def mulr(reg_a: int, reg_b: int, reg_c: int, registers: dict[int, int]):
        """
        mulr (multiply register) stores into register C the result of multiplying register A and register B.
        """
        if reg_a not in registers or reg_b not in registers or reg_c not in registers:
            raise ValueError("Invalid register index")
        registers[reg_c] = registers[reg_a] * registers[reg_b]

    @staticmethod
    def muli(reg_a: int, val_b: int, reg_c: int, registers: dict[int, int]):
        """
        muli (multiply immediate) stores into register C the result of multiplying register A and value B.
        """
        if reg_a not in registers or reg_c not in registers:
            raise ValueError("Invalid register index")
        registers[reg_c] = registers[reg_a] * val_b

    @staticmethod
    def banr(reg_a: int, reg_b: int, reg_c: int, registers: dict[int, int]):
        """
        banr (bitwise AND register) stores into register C the result of the bitwise AND of register A and register B.
        """
        if reg_a not in registers or reg_b not in registers or reg_c not in registers:
            raise ValueError("Invalid register index")
        registers[reg_c] = registers[reg_a] & registers[reg_b]

    @staticmethod
    def bani(reg_a: int, val_b: int, reg_c: int, registers: dict[int, int]):
        """
        bani (bitwise AND immediate) stores into register C the result of the bitwise AND of register A and value B.
        """
        if reg_a not in registers or reg_c not in registers:
            raise ValueError("Invalid register index")
        registers[reg_c] = registers[reg_a] & val_b

    @staticmethod
    def borr(reg_a: int, reg_b: int, reg_c: int, registers: dict[int, int]):
        """
        borr (bitwise OR register) stores into register C the result of the bitwise OR of register A and register B.
        """
        if reg_a not in registers or reg_b not in registers or reg_c not in registers:
            raise ValueError("Invalid register index")
        registers[reg_c] = registers[reg_a] | registers[reg_b]

    @staticmethod
    def bori(reg_a: int, val_b: int, reg_c: int, registers: dict[int, int]):
        """
        bori (bitwise OR immediate) stores into register C the result of the bitwise OR of register A and value B.
        """
        if reg_a not in registers or reg_c not in registers:
            raise ValueError("Invalid register index")
        registers[reg_c] = registers[reg_a] | val_b

    @staticmethod
    def setr(reg_a: int, _: int, reg_c: int, registers: dict[int, int]):
        """
        setr (set register) copies the contents of register A into register C. (Input B is ignored.)
        """
        if reg_a not in registers or reg_c not in registers:
            raise ValueError("Invalid register index")
        registers[reg_c] = registers[reg_a]

    @staticmethod
    def seti(val_a: int, _: int, reg_c: int, registers: dict[int, int]):
        """
        seti (set immediate) stores value A into register C. (Input B is ignored.)
        """
        if reg_c not in registers:
            raise ValueError("Invalid register index")
        registers[reg_c] = val_a

    @staticmethod
    def gtir(val_a: int, reg_b: int, reg_c: int, registers: dict[int, int]):
        """
        gtir (greater-than immediate/register) sets register C to 1 if value A is greater than register B. Otherwise, register C is set to 0.
        """
        if reg_b not in registers or reg_c not in registers:
            raise ValueError("Invalid register index")
        registers[reg_c] = 1 if val_a > registers[reg_b] else 0

    @staticmethod
    def gtri(reg_a: int, val_b: int, reg_c: int, registers: dict[int, int]):
        """
        gtri (greater-than register/immediate) sets register C to 1 if register A is greater than value B. Otherwise, register C is set to 0.
        """
        if reg_a not in registers or reg_c not in registers:
            raise ValueError("Invalid register index")
        registers[reg_c] = 1 if registers[reg_a] > val_b else 0

    @staticmethod
    def gtrr(reg_a: int, reg_b: int, reg_c: int, registers: dict[int, int]):
        """
        gtrr (greater-than register/register) sets register C to 1 if register A is greater than register B. Otherwise, register C is set to 0.
        """
        if reg_a not in registers or reg_b not in registers or reg_c not in registers:
            raise ValueError("Invalid register index")
        registers[reg_c] = 1 if registers[reg_a] > registers[reg_b] else 0

    @staticmethod
    def eqir(val_a: int, reg_b: int, reg_c: int, registers: dict[int, int]):
        """
        eqir (equal immediate/register) sets register C to 1 if value A is equal to register B. Otherwise, register C is set to 0.
        """
        if reg_b not in registers or reg_c not in registers:
            raise ValueError("Invalid register index")
        registers[reg_c] = 1 if val_a == registers[reg_b] else 0

    @staticmethod
    def eqri(reg_a: int, val_b: int, reg_c: int, registers: dict[int, int]):
        """
        eqri (equal register/immediate) sets register C to 1 if register A is equal to value B. Otherwise, register C is set to 0.
        """
        if reg_a not in registers or reg_c not in registers:
            raise ValueError("Invalid register index")
        registers[reg_c] = 1 if registers[reg_a] == val_b else 0

    @staticmethod
    def eqrr(reg_a: int, reg_b: int, reg_c: int, registers: dict[int, int]):
        """
        eqrr (equal register/register) sets register C to 1 if register A is equal to register B. Otherwise, register C is set to 0.
        """
        if reg_a not in registers or reg_b not in registers or reg_c not in registers:
            raise ValueError("Invalid register index")
        registers[reg_c] = 1 if registers[reg_a] == registers[reg_b] else 0


OPERATIONS = {
    "addr": Operation.addr,
    "addi": Operation.addi,
    "mulr": Operation.mulr,
    "muli": Operation.muli,
    "banr": Operation.banr,
    "bani": Operation.bani,
    "borr": Operation.borr,
    "bori": Operation.bori,
    "setr": Operation.setr,
    "seti": Operation.seti,
    "gtir": Operation.gtir,
    "gtri": Operation.gtri,
    "gtrr": Operation.gtrr,
    "eqir": Operation.eqir,
    "eqri": Operation.eqri,
    "eqrr": Operation.eqrr,
}


class Day16(Challenge):
    def read_file(self, filename) -> ParsedChallengeInput:
        samples_lines, program = tuple(super().read_file(filename, delimiter="\n\n\n\n"))
        samples = []
        for sample in samples_lines.split("\n\n"):
            before, instruction, after = sample.split("\n")
            before = tuple(int(x) for x in before.split("[")[1].split("]")[0].split(","))
            instruction = tuple(int(x) for x in instruction.split())
            after = tuple(int(x) for x in after.split("[")[1].split("]")[0].split(","))
            samples.append((before, instruction, after))
        program = [tuple(int(x) for x in line.split()) for line in program.split("\n")]
        return (samples, program)


    @staticmethod
    def solve_part1(
        parsed_input: ParsedChallengeInput,
    ):
        samples, _ = parsed_input
        count = 0
        for before, instruction, after in samples:
            _, a, b, c = instruction
            num_matching_operations = 0
            for operation in OPERATIONS.values():
                registers = {0: before[0], 1: before[1], 2: before[2], 3: before[3]}
                operation(a, b, c, registers)
                if (registers[0], registers[1], registers[2], registers[3]) == after:
                    num_matching_operations += 1
            if num_matching_operations >= 3:
                count += 1
        return count


    @staticmethod
    def solve_part2(
        parsed_input: ParsedChallengeInput,
    ):
        samples, program = parsed_input
        operation_code_mapping = {}
        for before, instruction, after in samples:
            opcode, a, b, c = instruction
            if opcode in operation_code_mapping:
                continue
            matching_operations = []
            for operation in OPERATIONS.values():
                if operation in operation_code_mapping.values():
                    continue
                registers = {0: before[0], 1: before[1], 2: before[2], 3: before[3]}
                operation(a, b, c, registers)
                if (registers[0], registers[1], registers[2], registers[3]) == after:
                    matching_operations.append(operation)
            num_matching_operations = len(matching_operations)
            if num_matching_operations == 1:
                operation_code_mapping[instruction[0]] = matching_operations[0]
            if len(operation_code_mapping) == len(OPERATIONS):
                break

        assert len(operation_code_mapping) == len(OPERATIONS), "Not all operation codes were mapped"

        registers = {0: 0, 1: 0, 2: 0, 3: 0}
        for opcode, a, b, c in program:
            operation = operation_code_mapping[opcode]
            operation(a, b, c, registers)

        return registers[0]


if __name__ == "__main__":
    Day16().solve_all()
