# https://adventofcode.com/2020/day/19
from solutions.challenge import Challenge


class Day19(Challenge):
    def read_file(self,filename,delimiter="\n\n"):
        rules,messages = tuple(x.split("\n") for x in super().read_file(filename,delimiter))
        rules_map = dict()
        for rule in rules:
            rule_number,rule = tuple(rule.split(": "))
            rules_map[rule_number] = [x[1:-1] if x[0] == "\"" else x.split(" ") for x in rule.split(" | ")]
        return rules_map,messages

    @staticmethod
    def validate_rule_option(message,rule_number,rule_option,rules_map):
        is_valid = False
        _message = message
        if not isinstance(rule_option,list):
            return _message[0] == rule_option,_message[1:]
        else:
            if rule_number in rule_option:
                idx = rule_option.index(rule_number)
                is_valid,_message = Day19.validate_rule_option(message,rule_number,rule_option[:idx],rules_map)
                if is_valid and len(rule_option[idx+1:]) > 0:
                    is_valid,_message = Day19.validate_rule_option(_message[::-1],rule_number,rule_option[idx+1:][::-1],rules_map)
                    _message = _message[::-1]
                if is_valid:
                    is_valid,_message = Day19.validate_rule_option(_message,rule_number,[rule_option[idx]],rules_map)
            else:
                for rule_option_number in rule_option:
                    is_valid,_message = Day19.validate_rule(rules_map,rule_option_number,_message)
                    if not is_valid:
                        break
        if not is_valid:
            _message = message
        return is_valid,_message

    @staticmethod
    def validate_rule(rules_map,rule_number,message):
        is_valid = False
        for rule_option in rules_map[rule_number]:
            is_valid,_message = Day19.validate_rule_option(message,rule_number,rule_option,rules_map)
            if is_valid:
                break
        return is_valid,_message

    @staticmethod
    def _match_seq(rules_map, seq, message, pos):
        positions = {pos}
        for rule_num in seq:
            next_positions = set()
            for p in positions:
                next_positions.update(Day19._match_rule(rules_map, rule_num, message, p))
            positions = next_positions
            if not positions:
                break
        return positions

    @staticmethod
    def _match_rule(rules_map, rule_number, message, pos):
        if pos >= len(message):
            return set()
        results = set()
        for option in rules_map[rule_number]:
            if not isinstance(option, list):
                if message[pos] == option:
                    results.add(pos + 1)
            else:
                results.update(Day19._match_seq(rules_map, option, message, pos))
        return results

    @staticmethod
    def solve(inputs, override_rules, soln_version: str = "optimized"):
        rules_map, messages = inputs
        if override_rules is not None:
            rules_map = {**rules_map, **override_rules}

        match soln_version:
            case "naive":
                num_valid = 0
                for message in messages:
                    any_valid, _message = Day19.validate_rule(rules_map, "0", message)
                    if any_valid and len(_message) == 0:
                        num_valid += 1
                return num_valid
            case "optimized":
                num_valid = 0
                for message in messages:
                    if len(message) in Day19._match_rule(rules_map, "0", message, 0):
                        num_valid += 1
                return num_valid
            case _:
                raise ValueError(f"Unsupported soln_version={soln_version}")

    @staticmethod
    def solve_part1(input, soln_version: str = "optimized"):
        return Day19.solve(input, None, soln_version=soln_version)

    @staticmethod
    def solve_part2(input, soln_version: str = "optimized"):
        return Day19.solve(
            input,
            {"8": [["42"], ["42", "8"]], "11": [["42", "31"], ["42", "11", "31"]]},
            soln_version=soln_version,
        )


if __name__ == "__main__":
    Day19().solve_all()
