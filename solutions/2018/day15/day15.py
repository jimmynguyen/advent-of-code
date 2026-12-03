# https://adventofcode.com/2018/day/15
from solutions.challenge import Challenge
from collections import defaultdict, deque


ParsedChallengeInput = tuple[dict[tuple[int,int],str],list[tuple[int,int,str]]]


NEIGHBOR_OFFSETS = [(-1, 0), (0, -1), (0, 1), (1, 0)]


def draw_grid(
    grid: dict[tuple[int,int],str],
    units: list[tuple[int,int,str]],
):
    units = {(y, x): (unit_type, unit_hp) for y, x, unit_type, unit_hp in units if unit_hp > 0}
    nrows = max(y for y, _ in grid.keys()) + 1
    ncols = max(x for _, x in grid.keys()) + 1
    grid_str = ""
    for y in range(nrows):
        suffix = "   "
        for x in range(ncols):
            if (y, x) in units:
                grid_str += units[(y, x)][0]
                suffix += f"{units[(y, x)][0]}({units[(y, x)][1]}), "
            else:
                grid_str += grid[(y, x)]
        grid_str += suffix.rstrip(", ") + "\n"
    print(grid_str)


class Day15(Challenge):
    @staticmethod
    def parse_input(lines: list[str]) -> ParsedChallengeInput:
        grid = defaultdict(lambda: "")
        units = []
        for y, line in enumerate(lines):
            for x, character in enumerate(line):
                if character in "EG":
                    units.append((y, x, character))
                    grid[(y, x)] = "."
                else:
                    grid[(y, x)] = character
        return grid, units


    def read_file(self,filename) -> ParsedChallengeInput:
        return self.parse_input(super().read_file(filename))


    @staticmethod
    def _apply_attack(
        units: list[tuple[int, int, str, int]],
        target: tuple[int, int, str, int],
        damage: int,
        allow_elf_deaths: bool,
    ) -> bool:
        """Apply damage to target in units, enforcing allow_elf_deaths, and return whether target died."""
        new_hp = target[3] - damage
        if not allow_elf_deaths and target[2] == "E" and new_hp <= 0:
            raise RuntimeError(f"Elf died at position {target[:2]}")
        idx_target = units.index(target)
        units[idx_target] = target[:3] + (new_hp,)
        return new_hp <= 0


    @staticmethod
    def solve_part1(
        parsed_input: ParsedChallengeInput,
        verbose: bool = False,
        init_hp: int = 200,
        elf_attack_power: int = 3,
        goblin_attack_power: int = 3,
        max_rounds: int = 1000,
        solution_version: str = "optimized_bfs_path_search",
        allow_elf_deaths: bool = True,
    ):
        match solution_version:
            case "bfs_path_search":
                is_empty = lambda grid, units, pos: grid[pos] == "." and pos not in {unit[:2] for unit in units if unit[3] > 0}
                find_neighbors = lambda pos: [(pos[0] + y_offset, pos[1] + x_offset) for y_offset, x_offset in NEIGHBOR_OFFSETS]
                grid, units = parsed_input
                units = [unit + (init_hp,) for unit in units]
                if verbose:
                    print(f"Initially:")
                    draw_grid(grid, units)
                num_rounds = 0
                while num_rounds < max_rounds:
                    for idx_unit, (y_unit, x_unit, unit_type, unit_hp) in enumerate(units):
                        if unit_hp <= 0:
                            continue
                        target_type = {"E":"G", "G":"E"}[unit_type]
                        targets = [target for target in units if target[2] == target_type and target[3] > 0]

                        if len(targets) == 0:
                            # no more targets, combat ends
                            total_remaining_hps = sum(unit[3] for unit in units if unit[3] > 0)
                            outcome = num_rounds * total_remaining_hps
                            if verbose:
                                print(f"Combat ends after {num_rounds} full rounds.\n{"Elves" if unit_type == "E" else "Goblins"} win with {total_remaining_hps} total hit points left\nOutcome: {num_rounds} * {total_remaining_hps} = {outcome}")
                            return outcome

                        unit_neighbors = find_neighbors((y_unit, x_unit))
                        neighbor_targets = [target for target in targets if target[:2] in unit_neighbors]
                        if len(neighbor_targets) == 0:
                            # move
                            in_range = set()
                            for y_target, x_target, _, _ in targets:
                                for pos_neighbor in find_neighbors((y_target, x_target)):
                                    if is_empty(grid, units, pos_neighbor):
                                        in_range.add(pos_neighbor)
                            queue = deque()
                            visited = {(y_unit, x_unit)}
                            for pos_neighbor in unit_neighbors:
                                if is_empty(grid, units, pos_neighbor):
                                    visited.add(pos_neighbor)
                                    queue.append([(y_unit, x_unit), pos_neighbor])
                            reachable = defaultdict(list)
                            min_path_length = None
                            while len(queue) > 0:
                                path = queue.popleft()
                                if min_path_length is not None and len(path) > min_path_length:
                                    break
                                if path[-1] in in_range:
                                    min_path_length = len(path)
                                    reachable[path[-1]].append(path)
                                    continue
                                for pos_neighbor in find_neighbors(path[-1]):
                                    if pos_neighbor not in visited and is_empty(grid, units, pos_neighbor):
                                        visited.add(pos_neighbor)
                                        queue.append(path + [pos_neighbor])
                            if len(reachable) > 0:
                                min_reachable_path = min(
                                    (path for paths in reachable.values() for path in paths),
                                    key=lambda path: (len(path), path[-1], path[1]),
                                )
                                units[idx_unit] = min_reachable_path[1] + (unit_type, unit_hp)
                                neighbor_targets = [target for target in targets if target[:2] in find_neighbors(units[idx_unit][:2])]

                        if len(neighbor_targets) > 0:
                            target = sorted(neighbor_targets, key=lambda target: (target[3], target[:2]))[0]
                            damage = elf_attack_power if unit_type == "E" else goblin_attack_power
                            Day15._apply_attack(units, target, damage, allow_elf_deaths)
                    units = sorted((unit for unit in units if unit[3] > 0), key=lambda unit: unit[:2])
                    num_rounds += 1
                    if verbose:
                        print(f"After {num_rounds} round{"s" if num_rounds > 1 else ""}:")
                        draw_grid(grid, units)
                raise RuntimeError(f"Failed to reach terminal state after {max_rounds} rounds")
            case "optimized_bfs_path_search":
                find_neighbors = lambda pos: [(pos[0] + y_offset, pos[1] + x_offset) for y_offset, x_offset in NEIGHBOR_OFFSETS]

                grid, units = parsed_input
                units = [unit + (init_hp,) for unit in units]

                if verbose:
                    print(f"Initially:")
                    draw_grid(grid, units)

                num_rounds = 0
                while num_rounds < max_rounds:
                    units.sort(key=lambda unit: unit[:2])

                    alive_positions = {unit[:2] for unit in units if unit[3] > 0}

                    for idx_unit, (y_unit, x_unit, unit_type, unit_hp) in enumerate(units):
                        if unit_hp <= 0:
                            # skip dead units
                            continue

                        target_type = "G" if unit_type == "E" else "E"
                        targets = [target for target in units if target[2] == target_type and target[3] > 0]

                        if len(targets) == 0:
                            # no more targets, combat ends
                            total_remaining_hps = sum(unit[3] for unit in units if unit[3] > 0)
                            outcome = num_rounds * total_remaining_hps
                            if verbose:
                                print(f"Combat ends after {num_rounds} full rounds.\n{"Elves" if unit_type == "E" else "Goblins"} win with {total_remaining_hps} total hit points left\nOutcome: {num_rounds} * {total_remaining_hps} = {outcome}")
                            return outcome

                        unit_neighbors = find_neighbors((y_unit, x_unit))
                        neighbor_targets = [target for target in targets if target[:2] in unit_neighbors]
                        if len(neighbor_targets) == 0:
                            # if no adjacent targets, move

                            # find in range positions of all targets
                            in_range = set()
                            for y_target, x_target, _, _ in targets:
                                for pos_neighbor in find_neighbors((y_target, x_target)):
                                    if grid[pos_neighbor] == "." and pos_neighbor not in alive_positions:
                                        in_range.add(pos_neighbor)

                            dist = {(y_unit, x_unit): 0}
                            first_step = {}
                            queue = deque()
                            for pos_neighbor in unit_neighbors:
                                if grid[pos_neighbor] == "." and pos_neighbor not in alive_positions:
                                    dist[pos_neighbor] = 1
                                    first_step[pos_neighbor] = pos_neighbor
                                    queue.append(pos_neighbor)

                            dist_best = None
                            best_targets = []

                            while len(queue) > 0:
                                pos_curr = queue.popleft()
                                dist_curr = dist[pos_curr]

                                if dist_best is not None and dist_curr > dist_best:
                                    break

                                if pos_curr in in_range:
                                    dist_best = dist_curr
                                    best_targets.append(pos_curr)
                                    continue

                                for pos_neighbor in find_neighbors(pos_curr):
                                    if grid[pos_neighbor] == "." and pos_neighbor not in alive_positions and pos_neighbor not in dist:
                                        dist[pos_neighbor] = dist_curr + 1
                                        first_step[pos_neighbor] = first_step[pos_curr]
                                        queue.append(pos_neighbor)

                            # move if reachable
                            if len(best_targets) > 0:
                                # reading-order smallest reachable tile
                                goal = min(best_targets)
                                move_to = first_step[goal]
                                units[idx_unit] = (move_to[0], move_to[1], unit_type, unit_hp)

                                # update alive_positions
                                alive_positions.remove((y_unit, x_unit))
                                alive_positions.add(move_to)

                            neighbor_targets = [target for target in targets if target[:2] in find_neighbors(units[idx_unit][:2])]

                        if len(neighbor_targets) > 0:
                            target = sorted(neighbor_targets, key=lambda target: (target[3], target[:2]))[0]
                            damage = elf_attack_power if unit_type == "E" else goblin_attack_power
                            if Day15._apply_attack(units, target, damage, allow_elf_deaths):
                                alive_positions.remove(target[:2])

                    units = [unit for unit in units if unit[3] > 0]
                    num_rounds += 1
                    if verbose:
                        print(f"After {num_rounds} round{"s" if num_rounds > 1 else ""}:")
                        draw_grid(grid, units)
                raise RuntimeError(f"Failed to reach terminal state after {max_rounds} rounds")
            case "distance_layer_bfs":
                grid, units = parsed_input
                units = [unit + (init_hp,) for unit in units]   # add HP
                num_rounds = 0

                while num_rounds < max_rounds:

                    # Sort per reading order
                    units.sort(key=lambda u: u[:2])

                    # Build fast lookup of living units
                    alive_positions = {u[:2] for u in units if u[3] > 0}

                    for i in range(len(units)):

                        y,x,utype,uhp = units[i]
                        if uhp <= 0:
                            continue  # skip dead

                        target_type = "G" if utype == "E" else "E"
                        targets = [t for t in units if t[2]==target_type and t[3]>0]

                        if not targets:
                            return num_rounds * sum(u[3] for u in units if u[3]>0)

                        # Attack candidates in range?
                        adjacent = {(y+dy, x+dx) for dy,dx in NEIGHBOR_OFFSETS}
                        adjacent_targets = [t for t in targets if t[:2] in adjacent]

                        if not adjacent_targets:
                            # find squares in range
                            in_range = set()
                            for ty,tx,_,_ in targets:
                                for dy,dx in NEIGHBOR_OFFSETS:
                                    ny,nx = ty+dy, tx+dx
                                    if grid[(ny,nx)] == "." and (ny,nx) not in alive_positions:
                                        in_range.add((ny,nx))

                            # BFS over distance grid
                            dist = { (y,x) : 0 }
                            q = deque([(y,x)])
                            dist_best = None
                            best_targets = []

                            while q:
                                cy,cx = q.popleft()
                                d = dist[(cy,cx)]

                                if dist_best is not None and d > dist_best:
                                    break  # all minimums processed

                                if (cy,cx) in in_range:
                                    dist_best = d
                                    best_targets.append((cy,cx))
                                    continue

                                for dy,dx in NEIGHBOR_OFFSETS:
                                    ny,nx = cy+dy, cx+dx
                                    if grid[(ny,nx)]=="." and (ny,nx) not in alive_positions and (ny,nx) not in dist:
                                        dist[(ny,nx)] = d+1
                                        q.append((ny,nx))

                            # Move if reachable
                            if best_targets:
                                # reading-order smallest reachable tile
                                goal = min(best_targets)

                                # walk backward from goal to find all first steps (dist == 1) on shortest paths
                                layer = {goal}
                                for d_layer in range(dist[goal], 1, -1):
                                    layer = {
                                        (py, px)
                                        for cy, cx in layer
                                        for dy, dx in NEIGHBOR_OFFSETS
                                        for py, px in [(cy + dy, cx + dx)]
                                        if dist.get((py, px)) == d_layer - 1
                                    }

                                move_to = min(layer)
                                units[i] = (move_to[0], move_to[1], utype, uhp)

                                # update alive_positions
                                alive_positions.remove((y, x))
                                alive_positions.add(move_to)

                                y, x = move_to

                            # check adjacency again for attack
                            adjacent = {(y+dy,x+dx) for dy,dx in NEIGHBOR_OFFSETS}
                            adjacent_targets = [t for t in targets if t[:2] in adjacent]

                        if adjacent_targets:
                            # select target by HP then reading order
                            tgt = min(adjacent_targets, key=lambda t: (t[3],t[0],t[1]))
                            damage = elf_attack_power if utype == "E" else goblin_attack_power
                            if Day15._apply_attack(units, tgt, damage, allow_elf_deaths):
                                alive_positions.remove(tgt[:2])
                    units = [u for u in units if u[3] > 0]
                    num_rounds += 1
                raise RuntimeError(f"Failed to reach terminal state after {max_rounds} rounds")
            case _:
                raise RuntimeError(f"Unsupported solution_version={solution_version}")


    @staticmethod
    def solve_part2(
        parsed_input: ParsedChallengeInput,
        min_elf_attack_power: int = 23,
        max_elf_attack_power: int = 1000,
        verbose: bool = False,
    ):
        for elf_attack_power in range(min_elf_attack_power, max_elf_attack_power + 1):
            try:
                return Day15.solve_part1(
                    parsed_input,
                    elf_attack_power=elf_attack_power,
                    goblin_attack_power=3,
                    verbose=verbose,
                    allow_elf_deaths=False,
                )
            except RuntimeError as e:
                if "Elf died" in str(e):
                    continue
                else:
                    raise RuntimeError(f"Unexpected error during part 2 search with elf_attack_power={elf_attack_power}: {e}")
        raise RuntimeError(f"Failed to find target attack power with max_elf_attack_power={max_elf_attack_power}")


if __name__ == "__main__":
    Day15().solve_all()
